// Package passone holds the pass-one helper's end-to-end contract (#1090). It
// is its own package so its first-test-file edit takes todd's fast path (#139,
// Q56): an engine-driving test is too costly to mutate under the check's
// deadline, and a package with no prior test file loses no coverage.
package passone

import (
	"bytes"
	"encoding/json"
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
// The helper's type check (#1119) is a net under this run. Add's and Decl's
// removed returns do not compile: Add loses its only return, Decl its return and
// leaves s unused. The planner switches each as a block rewrite (#1128), so the
// type check takes it out of the switch without a build, and typeCheckRemoved is
// positive. Loop's removed return spans the loop condition; that condition
// switches as the smaller site, so Loop's block rewrite falls back rather than
// switching. A mutant the check removes is in the switch for neither path — the
// wrapper's own build of it fails too — so it stays out of both the killed and
// the survivor set, and the sets still agree. The one build stands
// (wholeFallback is false), and the check ran, so it logs no problem on the
// pass 1 stats line.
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
		t.Fatal("no pass 1 stats line logged; the checks below would pass vacuously")
	}
	removed := 0.0
	for _, s := range stats {
		if s["wholeFallback"] == true {
			t.Errorf("pass 1 stats logged wholeFallback true; want false, the one build stands")
		}
		if s["typeCheckProblem"] != "" {
			t.Errorf("pass 1 stats logged typeCheckProblem %q; want none, the check ran", s["typeCheckProblem"])
		}
		if r, ok := s["typeCheckRemoved"].(float64); ok {
			removed += r
		}
	}
	if removed == 0 {
		t.Error("pass 1 stats logged no typeCheckRemoved; want the switched block rewrites that do not compile pruned")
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
