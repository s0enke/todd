package cached

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// clonesStore is one outcome store with what three stored in it for the tree
// of a check: the clone that asks, another clone and an older todd, which
// names no clone.
type clonesStore struct {
	asking   Check
	lines    *[]string
	own, two *outcomes.Check
	old      func(outcomes.Command, outcomes.Outcome)
}

func newClonesStore(t *testing.T) clonesStore {
	t.Helper()
	dir := t.TempDir()
	start := func(root string) (*outcomes.Check, outcomes.Run) {
		run := outcomes.Run{Root: root, Project: "one:", Clone: root}
		disk := vcstest.Memory{T: t, Top: root, NoRepo: true}
		tree, err := outcomes.Scan(disk, root)
		if err != nil {
			t.Fatal(err)
		}
		c := outcomes.StartWith(disk, dir, run, []byte("toolchain"), true)
		run.Tree, run.Fingerprint = tree, "toolchain"
		return c, run
	}
	root := t.TempDir()
	own, run := start(root)
	two, _ := start(t.TempDir())
	var lines []string
	log := func(msg string, args ...any) { lines = append(lines, fmt.Sprint(msg, " ", args)) }
	return clonesStore{
		asking: Check{
			Store:  func() *outcomes.Check { return own },
			Root:   root,
			Log:    log,
			Events: lined(log),
		},
		lines: &lines, own: own, two: two,
		old: func(command outcomes.Command, o outcomes.Outcome) {
			run.Command = command
			outcomes.Open(dir).Put(run.Key(), o)
		},
	}
}

// A hit on the results of units counts those that the clone stored itself and
// those of another clone; the rest is not known (#2084).
func TestAHitOnUnitsCountsTheClones(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		tests []string
		line  string
	}{
		{"its own", []string{"own"}, "hits 1 runs 0 own_clone 1"},
		{"another clone's", []string{"two"}, "hits 1 runs 0 other_clone 1"},
		{"without a clone", []string{"old"}, "hits 1 runs 0"},
		{"one of each and one to run", []string{"own", "two", "old", "none"}, "hits 3 runs 1 own_clone 1 other_clone 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newClonesStore(t)
			unit := func(test string) (outcomes.Command, outcomes.Outcome) {
				id := lang.UnitID{"p", test}
				return unitKey(id), outcome(id, true)
			}
			command, o := unit("own")
			s.own.Put(nil, command, o)
			command, o = unit("two")
			s.two.Put(nil, command, o)
			s.old(unit("old"))

			s.asking.Take(testrun.UnitsQ{Root: s.asking.Root, Units: unitsOf("p", tc.tests...)})

			if want := []string{"store hit [store tests " + tc.line + "]"}; !reflect.DeepEqual(*s.lines, want) {
				t.Errorf("logged %q, want %q", *s.lines, want)
			}
		})
	}
}

// A hit on names counts each name once: a name taken by its units is another
// clone's if one of them is, else not known if one of them is not (#2084).
func TestAHitOnNamesCountsTheClones(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		names []string
		line  string
	}{
		{"by name, its own", []string{"own"}, "hits 1 runs 0 own_clone 1"},
		{"by name, another clone's", []string{"two"}, "hits 1 runs 0 other_clone 1"},
		{"by name, without a clone", []string{"old"}, "hits 1 runs 0"},
		{"by units, its own", []string{"units own"}, "hits 1 runs 0 own_clone 1"},
		{"by units, one of another clone", []string{"units own two"}, "hits 1 runs 0 other_clone 1"},
		{"by units, one without a clone", []string{"units own old"}, "hits 1 runs 0"},
		{"by units and by name, and one to run", []string{"units own", "own", "two", "none"}, "hits 3 runs 1 own_clone 2 other_clone 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newClonesStore(t)
			own, two, old := lang.UnitID{"p", "u-own"}, lang.UnitID{"p", "u-two"}, lang.UnitID{"p", "u-old"}
			s.own.Put(nil, buildsKey, outcomes.Outcome{Result: lang.Green})
			s.own.Put(nil, unitKey(own), outcome(own, true))
			s.two.Put(nil, unitKey(two), outcome(two, true))
			s.old(unitKey(old), outcome(old, true))
			s.own.Put(nil, nameKey("own"), outcome(own, true))
			s.two.Put(nil, nameKey("two"), outcome(two, true))
			s.old(nameKey("old"), outcome(old, true))
			inner := &testruntest.Results{NamedA: []testrun.NamedA{{Result: lang.Green, Units: map[lang.UnitID]bool{{"p", "none"}: true}}}}

			Results{Inner: inner, Check: s.asking}.Named(testrun.NamedQ{Root: s.asking.Root, Names: tc.names, UnitsOf: func() map[string][]lang.UnitID {
				return map[string][]lang.UnitID{"units own": {own}, "units own two": {two, own}, "units own old": {old, own}}
			}})

			if want := []string{"store hit [store named tests " + tc.line + "]"}; !reflect.DeepEqual(*s.lines, want) {
				t.Errorf("logged %q, want %q", *s.lines, want)
			}
		})
	}
}
