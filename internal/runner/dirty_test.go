package runner

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// askedNames is toy whose runs note what they are asked for, one line per
// run. Its named run reports for each name: a fail_ test fails, a none_
// test matches nothing, a panic_ test panics, any other passes in two
// packages, with a data set in the first. Its units run passes each unit.
// Its fingerprint lets a check store its runs.
type askedNames struct {
	toy.Toy
	asked string
}

func (k askedNames) NamedTestsCommand(_ time.Duration, tests []string) []string {
	return append([]string{"sh", "-c", `log=$1; shift; echo "named $*" >> "$log"; for t; do case $t in fail_*) echo "fail $t";; none_*) ;; panic_*) echo "panic $t";; *) printf 'package p\npass %s\npass %s/set\npackage q\npass %s\n' "$t" "$t" "$t";; esac; done`, "sh", k.asked}, tests...)
}

func (k askedNames) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "units $*" >> "$log"; for t; do echo "pass $t"; done`, "sh", k.asked}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (askedNames) Fingerprint() []string { return []string{"echo", "asked names"} }

// The dirty run takes each name's stored units for the same tree (Q88,
// #595) and runs only the other names, which builds every package; it
// gives what one run of all the names gives. Only a green or red dirty run
// stores a name's units, a name that matched nothing none; a units run's
// per-test results are no dirty run's. A hit emits StoreHits.
func TestDirtyRunTakesStoredNames(t *testing.T) {
	for _, tc := range []struct {
		name          string
		units         []lang.Unit // run first, if any
		first, second []string
		asked         []string // by the second run
		hit           bool
		result        lang.Result // of one run of all the second names
		cause         string
		count         int // its units
	}{
		{"test results only", []lang.Unit{{Package: "p", Test: "a"}, {Package: "p", Test: "a/set"}, {Package: "q", Test: "a"}}, nil, []string{"a"}, []string{"named a"}, false, lang.Green, "", 3},
		{"each name stored", nil, []string{"a", "fail_b"}, []string{"a", "fail_b"}, nil, true, lang.Red, "", 4},
		{"a name more", nil, []string{"a"}, []string{"a", "c"}, []string{"named c"}, true, lang.Green, "", 6},
		{"a stored failure", nil, []string{"fail_b"}, []string{"fail_b", "c"}, []string{"named c"}, true, lang.Red, "", 4},
		{"an amber run", nil, []string{"a", "panic_b"}, []string{"a", "panic_b"}, []string{"named a panic_b"}, false, lang.Amber, "panic", 4},
		{"a name that matched nothing", nil, []string{"a", "none_c"}, []string{"none_c"}, []string{"named none_c"}, false, lang.Amber, "zero-tests", 0},
		{"the rest matched nothing", nil, []string{"a"}, []string{"a", "none_c"}, []string{"named none_c"}, true, lang.Green, "", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			k := askedNames{asked: filepath.Join(t.TempDir(), "asked")}
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: k, Root: root}
			if tc.units != nil {
				UnitsRunBy(git.Adapter{}, k, c, root, nil, tc.units)
			}
			if tc.first != nil {
				DirtyRun(git.Adapter{}, k, c, nil, root, tc.first)
			}
			before := toytest.AskedLines(t, k.asked)
			c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check
			var heard domaineventtest.Memory
			c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names

			r, cause, units := DirtyRun(git.Adapter{}, k, c, nil, root, tc.second)

			asked := toytest.AskedLines(t, k.asked)[len(before):]
			hit := slices.ContainsFunc(eventsOf[domainevent.StoreHits](&heard), func(e domainevent.StoreHits) bool { return e.Store == "named tests" })
			c.Outcomes = nil // one run of all the names
			wantR, wantCause, wantUnits := DirtyRun(git.Adapter{}, k, c, nil, root, tc.second)
			if !slices.Equal(asked, tc.asked) || hit != tc.hit || r != wantR || cause != wantCause || !maps.Equal(units, wantUnits) {
				t.Errorf("asked %q, store hit %v, got %v %q %v; want %q, a hit %v, %v %q %v", asked, hit, r, cause, units, tc.asked, tc.hit, wantR, wantCause, wantUnits)
			}
			if wantR != tc.result || wantCause != tc.cause || len(wantUnits) != tc.count {
				t.Errorf("one run: %v %q %v; want %v %q, %d units", wantR, wantCause, wantUnits, tc.result, tc.cause, tc.count)
			}
		})
	}
}

// A green or red dirty run built every package: each test's result is
// stored as a units run's (Q88, #595), so a units run of those tests on
// the same tree runs nothing.
func TestDirtyRunStoresTestResults(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := askedNames{asked: filepath.Join(t.TempDir(), "asked")}
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: k, Root: root}
	DirtyRun(git.Adapter{}, k, c, nil, root, []string{"a", "fail_b"})
	before := toytest.AskedLines(t, k.asked)
	c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check

	r, _, _, problem := UnitsRunBy(git.Adapter{}, k, c, root, nil, []lang.Unit{{Package: "p", Test: "a"}, {Package: "p", Test: "a/set"}, {Package: "q", Test: "a"}, {Package: "q", Test: "fail_b"}})

	if asked := toytest.AskedLines(t, k.asked)[len(before):]; len(asked) > 0 || r != lang.Red || problem != "" {
		t.Errorf("asked %q, result %v, problem %q; want nothing run, red", asked, r, problem)
	}
}
