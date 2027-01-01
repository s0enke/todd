package mutation

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

const (
	treeA = "add() {\n\tx=$(($1 + $2))\n\ty=$x\n\techo $y\n}\nmul() {\n\techo $(($1 * $2))\n}\n"
	treeB = "add() {\n\tx=$(($1 + $2))\n\ty=$x\n\techo $y\n}\nmul() {\n\techo $(($2 * $1))\n}\n"

	// The mutants of add, each caught by a test of its own.
	addByEach = "killed calc.toy 2 \tx=$(($1 + $2))\ncaught calc.toy 2 test_a\n" +
		"killed calc.toy 3 \ty=$x\ncaught calc.toy 3 test_b\n" +
		"killed calc.toy 4 \techo $y\ncaught calc.toy 4 test_c\n"
	addNotBuilt = "killed calc.toy 2 \tx=$(($1 + $2))\nunbuilt calc.toy 2 \tx=$(($1 + $2))\n"
)

// functionPass is one mapped pass one of add on the tree with calc.toy src.
type functionPass struct {
	src    string
	ids    map[string]string // of the chosen tests
	calls  map[string]string // by test, the digest of what it could call
	code   string            // of the function key
	why    string            // the function key is unknown
	reads  string            // what each mutant read that the function key lacks
	could  []string          // the tests that could call add
	report string
}

// functionRun is what a pass did: the functions that it ran, the mutants that
// it did not run again, its key lines, and the tests of the mutants that ran
// against some tests only.
type functionRun struct {
	funcs, kept, lines []string
	only               map[string][]string
}

// functionRuns are the passes in order on one store. The function key holds
// nothing of calc.toy but the code of the pass; the key of the tree holds all.
func functionRuns(t *testing.T, passes ...functionPass) []functionRun {
	t.Helper()
	root := fixture.Committed(t, map[string]string{"calc.toy": treeA, "calc_test.toy": "test_a() {\n\t:\n}\n"})
	l := typeChecked{}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics")
	var runs []functionRun
	seen := 0
	for _, p := range passes {
		var did functionRun
		run := func(sp spared, parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
			did.funcs, did.kept, did.only = slices.Clone(funcs), slices.Sorted(maps.Keys(sp.kept)), maps.Clone(sp.only)
			set := map[lang.Mutant]bool{}
			ms, _ := parse([]byte(p.report))
			for _, m := range ms {
				set[m] = true
			}
			return set, ""
		}
		oc := (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c)
		r := mappedRun{
			argv:      func(f string) []string { return []string{"run", f} },
			tests:     func([]string) (map[string]string, bool) { return p.ids, true },
			survivors: l.ParseSurvivors,
			set: func(_ func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
				return run(spared{}, parse, funcs)
			},
			partial: func(sp spared, _ func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
				return run(sp, parse, funcs)
			},
			functions: &answers{
				key:        "functions",
				view:       productionBut(l, func(path string) bool { return path == "calc.toy" }),
				oc:        oc.Production(func(path string) bool { return path == "calc.toy" }),
				production: map[string]string{},
				fresh:      func(*lang.Reads) string { return p.reads },
				of: func(_ string, ids map[string]string) (under, string) {
					tests := map[string]string{}
					for name, id := range ids {
						tests[name] = id + " " + p.calls[name]
					}
					return under{[]string{p.code}, tests, func(test string) bool { return slices.Contains(p.could, test) }}, p.why
				},
			},
		}
		files := map[string]string{"calc.toy": p.src}
		if _, problem := mappedPackageOf(l, c, oc, root, ".", []string{"add"}, "", files, files, func(lang.Mutant) bool { return true }, r); problem != "" {
			t.Fatal(problem)
		}
		all := functionLines(t, c.Metrics)
		did.lines, seen = all[seen:], len(all)
		runs = append(runs, did)
	}
	return runs
}

// functionLines are the lines of the metrics file at path on the keys of
// answers: "hit functions add", "miss tree add", or "functions not used add
// calc.toy:2 why".
func functionLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := []string{}
	for line := range strings.Lines(string(b)) {
		var rec struct {
			Msg, Store, Key, Function, Mutant, Why string
			Argv                                   []string
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if key, ok := strings.CutSuffix(rec.Msg, " key not used"); ok {
			lines = append(lines, strings.Join([]string{key, "not used", rec.Function, rec.Mutant, rec.Why}, " "))
		} else if rec.Store == "map pass one" {
			lines = append(lines, strings.TrimPrefix(rec.Msg, "store ")+" "+rec.Key+" "+rec.Argv[2])
		}
	}
	return lines
}

// each gives test_a, test_b and test_c the values a, b and c.
func each(a, b, c string) map[string]string {
	return map[string]string{"test_a": a, "test_b": b, "test_c": c}
}

// The function key keeps an answer while what the tests could call stays
// (#2069): the tree is another one in each second pass.
func TestAnswerUnderTheFunctionKey(t *testing.T) {
	first := functionPass{src: treeA, ids: each("1", "1", "1"), calls: each("1", "1", "1"), code: "x", could: []string{"test_a"}, report: addByEach}
	for _, tc := range []struct {
		name   string
		change func(*functionPass)
		want   functionRun
	}{
		{"a function that no test could call", func(*functionPass) {}, functionRun{lines: []string{"hit functions add"}}},
		{"a function that test_b could call", func(p *functionPass) { p.calls = each("1", "2", "1") },
			functionRun{funcs: []string{"add"}, kept: []string{"calc.toy:2", "calc.toy:4"}, lines: []string{"miss functions add"}}},
		{"a new test that is not chosen", func(p *functionPass) {
			p.calls = maps.Clone(p.calls)
			p.calls["test_new"] = "1"
		}, functionRun{lines: []string{"hit functions add"}}},
		{"a new test that is chosen", func(p *functionPass) {
			p.ids, p.calls = maps.Clone(p.ids), maps.Clone(p.calls)
			p.ids["test_new"], p.calls["test_new"] = "1", "1"
		}, functionRun{lines: []string{"hit functions add"}}},
		{"the code of the key", func(p *functionPass) { p.code = "y" }, functionRun{funcs: []string{"add"}, lines: []string{"miss functions add"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			second := first
			second.src = treeB
			tc.change(&second)
			sameRun(t, functionRuns(t, first, second)[1], tc.want)
		})
	}
}

// The answer of a tree outlives the one of another tree under the same
// function key (#2069): back on tree A, its answer is under the key of the
// tree, so no mutant runs.
func TestBackOnATreeNoMutantRunsAgain(t *testing.T) {
	a := functionPass{src: treeA, ids: each("1", "1", "1"), calls: each("1", "1", "1"), report: addByEach}
	b := a
	b.src, b.calls = treeB, each("2", "2", "2")
	sameRun(t, functionRuns(t, a, b, a)[2], functionRun{lines: []string{"hit tree add"}})
}

// If no answer holds, the mutants kept are those of the answer that keeps the
// most, and of the narrowest key if two keep as many (#2069). The first pass
// has the answer of tree A, the second that of the function key.
func TestTheAnswerThatKeepsTheMostIsUsed(t *testing.T) {
	pass := func(src string, ids, calls map[string]string) functionPass {
		return functionPass{src: src, ids: ids, calls: calls, report: addByEach}
	}
	one := each("1", "1", "1")
	for _, tc := range []struct {
		name                 string
		first, second, third functionPass
		want                 []string
	}{
		{"the function key", pass(treeA, one, one), pass(treeB, each("1", "2", "1"), one), pass(treeA, each("1", "2", "2"), one), []string{"calc.toy:2", "calc.toy:3"}},
		{"the key of the tree", pass(treeA, one, one), pass(treeB, one, each("1", "2", "2")), pass(treeA, each("1", "1", "2"), one), []string{"calc.toy:2", "calc.toy:3"}},
		{"as many", pass(treeA, one, one), pass(treeB, each("2", "2", "2"), one), pass(treeA, each("2", "1", "3"), one), []string{"calc.toy:2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := functionRuns(t, tc.first, tc.second, tc.third)[2]
			sameRun(t, got, functionRun{funcs: []string{"add"}, kept: tc.want, lines: []string{"miss functions add"}})
		})
	}
}

// Under the function key a mutant that does not compile is kept only while a
// test that could call its function is unchanged (#2069): the signature of a
// callee may be another one now, and then the mutant may compile.
func TestAMutantThatDoesNotCompileUnderTheFunctionKey(t *testing.T) {
	for _, tc := range []struct {
		name  string
		now   map[string]string
		could []string
		runs  []string
	}{
		{"a callee has another signature", each("2", "2", "2"), []string{"test_a", "test_b", "test_c"}, []string{"add"}},
		{"a test that could call it is unchanged", each("1", "2", "1"), []string{"test_a", "test_b"}, nil},
		{"only tests that could not call it are unchanged", each("2", "1", "1"), []string{"test_a"}, []string{"add"}},
		{"no test could call it", each("1", "1", "1"), nil, []string{"add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := functionPass{src: treeA, ids: each("1", "1", "1"), calls: each("1", "1", "1"), could: tc.could, report: addNotBuilt}
			second := first
			second.src, second.calls = treeB, tc.now
			if got := functionRuns(t, first, second)[1]; !slices.Equal(got.funcs, tc.runs) || len(got.kept) != 0 {
				t.Errorf("run of %v, kept %v; want a run of %v, none kept", got.funcs, got.kept, tc.runs)
			}
		})
	}
}

// A mutant that no test caught runs again against the tests that could call a
// changed function, also if their ids are the same (#2069).
func TestAMutantNotCaughtRunsAgainstTheTestsWithAnotherDigest(t *testing.T) {
	first := functionPass{src: treeA, ids: each("1", "1", "1"), calls: each("1", "1", "1"), report: "survived calc.toy 4 \techo $y\n"}
	second := first
	second.src, second.calls = treeB, each("1", "2", "1")

	got := functionRuns(t, first, second)[1]

	if want := map[string][]string{"calc.toy:4": {"test_b"}}; !maps.EqualFunc(got.only, want, slices.Equal) {
		t.Errorf("runs against %v only, want %v", got.only, want)
	}
}

// An answer that the function key can't have is under the key of the tree
// only, and the metrics say why (#2069).
func TestWhyTheFunctionKeyIsNotUsed(t *testing.T) {
	for _, tc := range []struct {
		name        string
		reads, why  string
		first, same []string // the lines on a new tree, and on the same one
	}{
		{"a mutant read something new", "file DATA", "", []string{"miss functions add", "functions not used add calc.toy:2 file DATA"}, []string{"hit tree add"}},
		{"unknown", "", "test test_a is not listed", []string{"functions not used add  test test_a is not listed", "miss tree add"}, []string{"functions not used add  test test_a is not listed", "hit tree add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := functionPass{src: treeA, ids: each("1", "1", "1"), calls: each("1", "1", "1"), reads: tc.reads, why: tc.why, report: addByEach}
			b := a
			b.src = treeB
			runs := functionRuns(t, a, a, b)
			sameRun(t, runs[0], functionRun{funcs: []string{"add"}, lines: tc.first})
			sameRun(t, runs[1], functionRun{lines: tc.same})
			sameRun(t, runs[2], functionRun{funcs: []string{"add"}, lines: tc.first})
		})
	}
}

func sameRun(t *testing.T, got, want functionRun) {
	t.Helper()
	if !slices.Equal(got.funcs, want.funcs) || !slices.Equal(got.kept, want.kept) || !slices.Equal(got.lines, want.lines) {
		t.Errorf("run of %q, kept %q, lines %q; want %q, %q, %q", got.funcs, got.kept, got.lines, want.funcs, want.kept, want.lines)
	}
}
