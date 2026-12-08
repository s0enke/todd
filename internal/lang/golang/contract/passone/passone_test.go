// Package passone holds the pass-one helper's end-to-end contract (#1090). It
// is its own package so its first-test-file edit takes todd's fast path (#139,
// Q56): an engine-driving test is too costly to mutate under the check's
// deadline, and a package with no prior test file loses no coverage.
package passone

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// The embedded pass-one helper is a drop-in for the mutation tool's own run
// (#1090): over a package with a killed mutant (Add, which TestAdd pins), a
// surviving one (Sign, which no test runs) and ones that do not compile (a
// removed return), TODD_PASS_ONE=helper leaves the same killed set and the same
// survivor set as the wrapper. maps.Equal is per-mutant, so the agreement is
// per-mutator too; the failure message groups the divergence by mutator name.
// A non-compiling mutant is skipped by both paths, so it is in neither set —
// were one path to count it killed, the killed sets would differ here.
//
// Decl and Loop add mutants whose switched branch does not compile (#1119): a
// removed return leaves the function with no value to return, a loop condition
// that leaves i unused is a build error. The helper's type check takes each out
// of the switch before the build, so the one build stands (wholeFallback is
// false) and the helper logs one "pass 1 type-check removed" line per removed
// mutant, naming it by file, line and mutator. Decl's s := a + b and Loop's
// t := 0 are short var decls, which the planner sends to their own build, so
// they are not in that set.
func TestPassOneMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nfunc Decl(a, b int) int { s := a + b; return s * 2 }\n\nfunc Loop(n int) int { t := 0; for i := 0; i < n; { t++; n-- }; return t }\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n",
	})
	l := golang.Go{}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	set := func(env []string, parse func([]byte) ([]lang.Mutant, error)) map[lang.Mutant]bool {
		t.Helper()
		out, problem := mutation.Set(l, l, runner.ConfigFrom(env), parse, root, "calc", nil, nil)
		if problem != "" {
			t.Fatal(problem)
		}
		return out
	}
	off := []string{"GOFLAGS="}
	on := []string{"TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "GOFLAGS="}

	killedOff, killedOn := set(off, l.ParseMutation), set(on, l.ParseMutation)
	survOff, survOn := set(off, l.ParseSurvivors), set(on, l.ParseSurvivors)

	if !maps.Equal(killedOff, killedOn) {
		t.Errorf("killed differ by mutator: helper %v, wrapper %v", byMutator(killedOn), byMutator(killedOff))
	}
	if !maps.Equal(survOff, survOn) {
		t.Errorf("survivors differ by mutator: helper %v, wrapper %v", byMutator(survOn), byMutator(survOff))
	}
	if len(killedOn) == 0 || len(survOn) == 0 {
		t.Fatalf("want both a killed and a surviving mutant; killed %d, survived %d", len(killedOn), len(survOn))
	}

	stats := metricsNamed(t, metrics, "pass 1 stats")
	if len(stats) == 0 {
		t.Fatal("no pass 1 stats line logged; the wholeFallback check below would pass vacuously")
	}
	for _, s := range stats {
		if s["wholeFallback"] == true {
			t.Errorf("pass 1 stats logged wholeFallback true; want false, the one build stands")
		}
	}
	got := removedLines(t, metrics)
	want := []string{
		"calc/calc.go:11 statement/remove",
		"calc/calc.go:14 statement/remove",
		"calc/calc.go:16 loop/condition",
		"calc/calc.go:16 statement/remove",
		"calc/calc.go:4 statement/remove",
	}
	if !slices.Equal(got, want) {
		t.Errorf("pass 1 type-check removed lines = %v; want %v", got, want)
	}
}

// enabledMutators are the mutators todd enables for mutago (the enable_mutators
// list in golang/mutation.go's mutagoRun). calc below must yield at least one
// mutant of each; if the enabled list changes, this test fails until the
// fixture follows.
var enabledMutators = []string{
	"arithmetic/assignment", "arithmetic/base", "arithmetic/bitwise",
	"branch/case", "branch/else", "branch/if",
	"conditional/negated", "expression/comparison", "expression/logical",
	"expression/remove", "loop/break", "loop/condition",
	"numbers/decrementer", "numbers/incrementer", "statement/remove",
}

// calc exercises every enabled mutator: arithmetic (+, +=, &), comparisons,
// logical operators, if/else, a switch with cases, a for loop with a condition
// and a break, integer literals, and plain statements.
const calc = `package calc

func Calc(a, b, n int, p, q bool) int {
	s := a + b
	s += n
	m := a & b
	k := 5
	if p && q {
		s = s + k
	} else {
		s = s - m
	}
	if a < b {
		s = s * 2
	}
	switch n {
	case 1:
		s = s + 1
	case 2:
		s = s - 1
	}
	for i := 0; i < n; i++ {
		if s > 100 {
			break
		}
		s += i
	}
	return s
}
`

// Every enabled mutator is produced on a package that exercises it, and each of
// its mutants' diffs applies to the source and changes it (#1090). The listing
// is one mutago run with no per-mutant build, and ApplyDiff is a string edit,
// so this stays cheap as the fixture widens. The run-agreement above is on a
// small fixture to fit the check's deadline; the helper's run path is
// mutator-agnostic once the overlay applies, but its overlay step is ApplyDiff,
// whose input (the mutator's diff) differs in shape per mutator — a diff that
// does not apply would make the helper error the mutant and rerun it through
// mutago, a cost #1093's timing would hide. This pins both.
func TestPassOneListsEveryEnabledMutator(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      calc,
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestCalc(t *testing.T) {\n\tif Calc(2, 3, 1, true, true) != 23 {\n\t\tt.Fatal(\"Calc\")\n\t}\n}\n",
	})
	listing, problem := mutation.List(golang.Go{}, runner.ConfigFrom([]string{"GOFLAGS="}), root, nil, "calc", nil)
	if problem != "" {
		t.Fatal(problem)
	}

	listed := map[string]int{}
	var unappliable []string
	src := map[string]string{}
	for _, m := range listing {
		listed[m.Mutator]++
		if _, ok := src[m.File]; !ok {
			b, err := os.ReadFile(filepath.Join(root, m.File))
			if err != nil {
				t.Fatal(err)
			}
			src[m.File] = string(b)
		}
		out, err := judge.ApplyDiff(src[m.File], m.Diff)
		if err != nil || out == src[m.File] {
			unappliable = append(unappliable, m.Mutator+" "+m.ID)
		}
	}
	for _, name := range enabledMutators {
		if listed[name] == 0 {
			t.Errorf("no %s mutant in the listing; widen calc to exercise it", name)
		}
	}
	if len(unappliable) > 0 {
		slices.Sort(unappliable)
		t.Errorf("mutants whose diff does not apply or does not change the source: %v", unappliable)
	}
}

// byMutator groups a mutant set's ids by mutator name, each sorted.
func byMutator(set map[lang.Mutant]bool) map[string][]string {
	out := map[string][]string{}
	for m := range set {
		out[m.Mutator] = append(out[m.Mutator], m.ID)
	}
	for _, ids := range out {
		slices.Sort(ids)
	}
	return out
}

// metricsNamed are the metrics lines of the file at path whose msg is the
// given one.
func metricsNamed(t *testing.T, path, msg string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if err := d.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

// removedLines are the "file:line mutator" of each "pass 1 type-check removed"
// line, deduped (the helper runs once per Set call) and sorted.
func removedLines(t *testing.T, path string) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, m := range metricsNamed(t, path, "pass 1 type-check removed") {
		seen[fmt.Sprintf("%s:%d %s", m["file"], int(m["line"].(float64)), m["mutator"])] = true
	}
	out := slices.Collect(maps.Keys(seen))
	slices.Sort(out)
	return out
}
