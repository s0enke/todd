package runner

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// askedPackages is askedNames whose units run reports each unit in its own
// package, a data set with its test, as Go does; a fail_ test fails, and a
// whole package is the test s with a failing data set. Its run by name of a
// broken_, garbled_, late_ or slow_ test fails without output, fails with
// output no one can read, fails after a pass, or never ends.
type askedPackages struct{ askedNames }

func (k askedPackages) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "units $*" >> "$log"; while [ $# -gt 0 ]; do echo "package $1"; case $2 in "") printf 'pass s/known\nfail s/new\nfail s\n';; fail_*) echo "fail $2";; */*) printf 'pass %s\npass %s\n' "$2" "${2%%/*}";; *) echo "pass $2";; esac; shift 2; done`, "sh", k.asked}
	for _, u := range units {
		argv = append(argv, u.Package, u.Test)
	}
	return argv
}

func (k askedPackages) NamedTestsCommand(limit time.Duration, tests []string) []string {
	kind, _, _ := strings.Cut(tests[0], "_")
	script, ok := map[string]string{"broken": "exit 3", "garbled": "echo garbled; exit 3", "late": "echo pass late_x; exit 3", "slow": "sleep 60"}[kind]
	if !ok {
		return k.askedNames.NamedTestsCommand(limit, tests)
	}
	return []string{"sh", "-c", `echo "named $2" >> "$1"; ` + script, "sh", k.asked, tests[0]}
}

// NamedByUnits answers a name from the stored results of its units, as a
// units run stored them (#1077), if each unit has one and a run by name saw
// that the tree builds; the other names run by name. A test of which only a
// data set ran has no stored result: its other data sets are unknown.
func TestNamedByUnitsTakesUnitResults(t *testing.T) {
	built := []string{"none_x"} // matches nothing: it only builds
	of := map[string][]lang.UnitID{"a": {{"p", "a"}, {"q", "a"}}, "fail_b": {{"p", "fail_b"}}, "c": {{"p", "c"}}, "none_c": {{"p", "none_c"}}, "panic_c": {{"p", "panic_c"}}, "s": {{"p", "s"}}}
	both := []lang.Unit{{Package: "p", Test: "a"}, {Package: "q", Test: "a"}}
	failing := []lang.Unit{{Package: "p", Test: "fail_b"}}
	dataSet := []lang.Unit{{Package: "p", Test: "a/known"}, {Package: "q", Test: "a"}}
	for _, tc := range []struct {
		name    string
		dirty   []string    // the run by name before, if any
		units   []lang.Unit // the units run before
		confirm bool
		names   []string
		asked   []string // by NamedByUnits
		hits    int      // names taken; 0: no event
		result  lang.Result
		cause   string
	}{
		{"each unit stored", built, both, false, []string{"a"}, nil, 1, lang.Green, ""},
		{"a stored failure", built, failing, false, []string{"fail_b"}, nil, 1, lang.Red, ""},
		{"no run built the tree", nil, both, false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"the run by name panicked", []string{"panic_x"}, both, false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"the run by name failed without output", []string{"broken_x"}, both, false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"the run by name failed unread", []string{"garbled_x"}, both, false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"the run by name failed after a pass", []string{"late_x"}, both, false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"the run by name timed out", []string{"slow_x"}, both, false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"a green run by name built the tree", []string{"d"}, both, false, []string{"a"}, nil, 1, lang.Green, ""},
		{"a red run by name built the tree", []string{"fail_x"}, both, false, []string{"a"}, nil, 1, lang.Green, ""},
		{"a unit of another package not stored", built, both[:1], false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"only a data set of the test ran", built, dataSet, false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"a data set ran and the whole test", built, append(dataSet[:2:2], both[0]), false, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"a data set no map knows failed in the package's run", built, []lang.Unit{{Package: "p"}}, false, []string{"s"}, nil, 1, lang.Red, ""},
		{"a name of no unit", built, both, false, []string{"d"}, []string{"named d"}, 0, lang.Green, ""},
		{"a name of no unit beside a stored one", built, both, false, []string{"a", "d"}, []string{"named d"}, 1, lang.Green, ""},
		{"a name of no unit matches nothing", built, both, false, []string{"none_d"}, []string{"named none_d"}, 0, lang.Amber, "zero-tests"},
		{"a confirmation run", built, both, true, []string{"a"}, []string{"named a"}, 0, lang.Green, ""},
		{"a name more", built, both, false, []string{"a", "c"}, []string{"named c"}, 1, lang.Green, ""},
		{"a stored failure and a name more", built, failing, false, []string{"fail_b", "c"}, []string{"named c"}, 1, lang.Red, ""},
		{"the rest gave no result: nothing matched, or it failed before any test", built, both, false, []string{"a", "none_c"}, []string{"named none_c", "named a none_c"}, 1, lang.Green, ""},
		{"the rest panicked", built, both, false, []string{"a", "panic_c"}, []string{"named panic_c"}, 1, lang.Amber, "panic"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "") // the tests run on the host
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			k := askedPackages{askedNames{asked: filepath.Join(t.TempDir(), "asked")}}
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: k, Root: root}
			if tc.dirty != nil {
				run := c
				if tc.dirty[0] == "slow_x" {
					run.After = afterFileHas(t, k.asked, "slow_x") // the limit fires once the run asked for it
				}
				DirtyRun(git.Adapter{}, k, run, nil, root, tc.dirty)
			}
			UnitsRunBy(git.Adapter{}, k, c, root, nil, tc.units)
			before := toytest.AskedLines(t, k.asked)
			c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check, same tree
			var heard domaineventtest.Memory
			c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names
			c.Confirm = tc.confirm

			r, cause, problem := NamedByUnits(git.Adapter{}, k, c, root, nil, tc.names, func() map[string][]lang.UnitID { return of })

			asked := toytest.AskedLines(t, k.asked)[len(before):]
			if problem != "" || r != tc.result || cause != tc.cause || !slices.Equal(asked, tc.asked) {
				t.Errorf("asked %q, got %v %q (problem %q); want %q, %v %q", asked, r, cause, problem, tc.asked, tc.result, tc.cause)
			}
			var hits, left int
			for _, e := range eventsOf[domainevent.StoreHits](&heard) {
				if e.Store == "named tests" {
					hits, left = len(e.Hits), e.Runs
				}
			}
			if hits != tc.hits || hits > 0 && left != len(tc.names)-hits {
				t.Errorf("store hits: %v hits, %v to run; want %v of %d", hits, left, tc.hits, len(tc.names))
			}
		})
	}
}

// A rest that matches nothing runs once if a run by name stored every taken
// name: a second run would ask for the same rest again (#1077).
func TestNamedByUnitsRunsAnEmptyRestOnce(t *testing.T) {
	of := map[string][]lang.UnitID{"a": {{"p", "a"}}, "fail_b": {{"p", "fail_b"}}, "c": {{"p", "c"}}}
	stored := []lang.Unit{{Package: "p", Test: "a"}, {Package: "p", Test: "fail_b"}, {Package: "p", Test: "c"}}
	for _, tc := range []struct {
		name   string
		dirty  []string // the run by name before
		names  []string
		asked  []string // by NamedByUnits
		result lang.Result
	}{
		{"stored by name", []string{"a"}, []string{"a", "none_x"}, []string{"named none_x"}, lang.Green},
		{"a failure stored by name", []string{"fail_b"}, []string{"fail_b", "none_x"}, []string{"named none_x"}, lang.Red},
		{"the last one only by unit", []string{"a"}, []string{"a", "c", "none_x"}, []string{"named none_x", "named c none_x"}, lang.Green},
		{"the first one only by unit", []string{"a"}, []string{"c", "a", "none_x"}, []string{"named none_x", "named c none_x"}, lang.Green},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "") // the tests run on the host
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			k := askedPackages{askedNames{asked: filepath.Join(t.TempDir(), "asked")}}
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: k, Root: root}
			DirtyRun(git.Adapter{}, k, c, nil, root, tc.dirty)
			UnitsRunBy(git.Adapter{}, k, c, root, nil, stored)
			before := toytest.AskedLines(t, k.asked)
			c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check, same tree

			r, cause, problem := NamedByUnits(git.Adapter{}, k, c, root, nil, tc.names, func() map[string][]lang.UnitID { return of })

			asked := toytest.AskedLines(t, k.asked)[len(before):]
			if problem != "" || cause != "" || r != tc.result || !slices.Equal(asked, tc.asked) {
				t.Errorf("asked %q, got %v %q (problem %q); want %q, %v", asked, r, cause, problem, tc.asked, tc.result)
			}
		})
	}
}

// chancePackages is askedPackages whose units run fails the test a of p, which
// its run by name passes: a failure by chance.
type chancePackages struct{ askedPackages }

func (chancePackages) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sh", "-c", `echo "package p"; echo "fail a"; exit 1`}
}

// Beside a rest that matches nothing, the taken names' results are those of
// the runs by name, as a second run by name would give them (#1077).
func TestNamedByUnitsAnswersAnEmptyRestByName(t *testing.T) {
	t.Setenv("TODD_EXEC", "") // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := chancePackages{askedPackages{askedNames{asked: filepath.Join(t.TempDir(), "asked")}}}
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: k, Root: root}
	DirtyRun(git.Adapter{}, k, c, nil, root, []string{"a"})
	UnitsRunBy(git.Adapter{}, k, c, root, nil, []lang.Unit{{Package: "p"}}) // a whole package takes no stored result
	before := toytest.AskedLines(t, k.asked)
	c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check, same tree
	of := map[string][]lang.UnitID{"a": {{"p", "a"}}}

	if r, _, _ := NamedByUnits(git.Adapter{}, k, c, root, nil, []string{"a"}, func() map[string][]lang.UnitID { return of }); r != lang.Red {
		t.Fatalf("the units run's stored failure: got %v, want red", r)
	}
	r, cause, problem := NamedByUnits(git.Adapter{}, k, c, root, nil, []string{"a", "none_x"}, func() map[string][]lang.UnitID { return of })

	asked := toytest.AskedLines(t, k.asked)[len(before):]
	if problem != "" || cause != "" || r != lang.Green || !slices.Equal(asked, []string{"named none_x"}) {
		t.Errorf("asked %q, got %v %q (problem %q); want none_x once and green", asked, r, cause, problem)
	}
}

// A run by name that cannot start is a problem (#1077).
func TestNamedByUnitsProblem(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")

	if _, _, problem := NamedByUnits(git.Adapter{}, askedPackages{}, LoadConfig(), missing, nil, []string{"a"}, nil); problem == "" {
		t.Error("a root that cannot be copied: want a problem")
	}
}
