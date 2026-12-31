package testruntest

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/testrun"
)

// KeptRow is a row of the contract of testrun.KeptMaps (#1726): what a store
// answers after some saves.
type KeptRow struct {
	Name string
	// Project is the one that root and other are clones of (#2081); "" if each
	// is a project of its own.
	Project string
	// Do saves in a store that has nothing for the projects root and other.
	Do func(k testrun.KeptMaps, root, other string) error
	// See asks the store, Want is what it then answers.
	See  func(k testrun.KeptMaps, root, other string) []string
	Want []string
}

// CheckNew runs the row on the store that store makes for its project, which
// has nothing yet.
func (r KeptRow) CheckNew(store func(project string) testrun.KeptMaps, root, other string) error {
	return r.Check(store(r.Project), root, other)
}

// Check runs the row on k, which has nothing for root and other yet.
func (r KeptRow) Check(k testrun.KeptMaps, root, other string) error {
	if err := r.Do(k, root, other); err != nil {
		return fmt.Errorf("a save failed: %w", err)
	}
	if got := r.See(k, root, other); !slices.Equal(got, r.Want) {
		return fmt.Errorf("the store answers %q, want %q", got, r.Want)
	}
	return nil
}

// The trees of the rows: near differs from now in one file, far in two.
var (
	now  = covermap.Tree{Files: map[string]string{"a.go": "1", "b.go": "1"}, Environment: "go1"}
	near = covermap.Tree{Files: map[string]string{"a.go": "1", "b.go": "2"}, Environment: "go1"}
	far  = covermap.Tree{Files: map[string]string{"a.go": "2", "b.go": "2"}, Environment: "go1"}
	// tied is as near to now as near is.
	tied = covermap.Tree{Files: map[string]string{"a.go": "2", "b.go": "1"}, Environment: "go1"}
	// moved has the files of now in another environment.
	moved = covermap.Tree{Files: map[string]string{"a.go": "1", "b.go": "1"}, Environment: "go2"}
)

// mapOf is a map of tree that the rows tell from others by name.
func mapOf(tree covermap.Tree, name string) covermap.Taken {
	return covermap.Taken{Tree: tree, TestPackages: []string{name}}
}

// nameOf is the name that mapOf gave c, or "none" without a map.
func nameOf(c covermap.Taken, ok bool) string {
	if !ok {
		return "none"
	}
	return strings.Join(c.TestPackages, " ")
}

// answers are the names of what k has for root and the tree now: the latest
// map, the nearest, the one of now, the one of HEAD and the one of the last
// green, and then the proven maps.
func answers(k testrun.KeptMaps, root string) []string {
	names := []string{
		nameOf(k.Latest(root)),
		nameOf(k.Nearest(root, now)),
		nameOf(k.Of(root, now)),
		nameOf(k.Head(root)),
		nameOf(k.LastGreen(root)),
	}
	for _, c := range k.Proven(root) {
		names = append(names, nameOf(c, true))
	}
	return names
}

// nearestProven are the names of the nearest proven maps that k has for root
// and the tree now.
func nearestProven(k testrun.KeptMaps, root string) (names []string) {
	for _, c := range k.NearestProven(root, now) {
		names = append(names, nameOf(c, true))
	}
	return names
}

// ofRoot and ofOther are the answers for one of the two projects.
func ofRoot(k testrun.KeptMaps, root, _ string) []string { return answers(k, root) }

func ofOther(k testrun.KeptMaps, _, other string) []string { return answers(k, other) }

// saved saves the maps in their order.
func saved(maps ...covermap.Taken) func(testrun.KeptMaps, string, string) error {
	return func(k testrun.KeptMaps, root, _ string) (err error) {
		for _, c := range maps {
			err = errors.Join(err, k.Save(root, c))
		}
		return err
	}
}

// KeptRows is the contract of testrun.KeptMaps: each adapter runs every row.
var KeptRows = []KeptRow{
	{
		Name: "nothing before a save",
		Do:   saved(),
		See:  ofRoot,
		Want: []string{"none", "none", "none", "none", "none"},
	},
	{
		Name: "a saved map is the latest, the nearest and the one of its tree",
		Do:   saved(mapOf(now, "a")),
		See:  ofRoot,
		Want: []string{"a", "a", "a", "none", "none"},
	},
	{
		Name: "another root sees nothing",
		Do: func(k testrun.KeptMaps, root, _ string) error {
			c := mapOf(now, "a")
			return errors.Join(k.Save(root, c), k.SaveHead(root, c), k.SaveLastGreen(root, c), k.SaveProven(root, c))
		},
		See:  ofOther,
		Want: []string{"none", "none", "none", "none", "none"},
	},
	{
		Name: "the latest is the map saved last, the nearest the one of the fewest other files",
		Do:   saved(mapOf(near, "near"), mapOf(far, "far")),
		See:  ofRoot,
		Want: []string{"far", "near", "none", "none", "none"},
	},
	{
		Name: "a tie goes to the map saved last",
		Do:   saved(mapOf(near, "first"), mapOf(tied, "last")),
		See:  ofRoot,
		Want: []string{"last", "last", "none", "none", "none"},
	},
	{
		Name: "saved again gives the new map",
		Do:   saved(mapOf(now, "old"), mapOf(far, "far"), mapOf(now, "new")),
		See:  ofRoot,
		Want: []string{"new", "new", "new", "none", "none"},
	},
	{
		Name: "saved again keeps the map of another tree",
		Do:   saved(mapOf(now, "a"), mapOf(far, "old"), mapOf(far, "new")),
		See:  ofRoot,
		Want: []string{"new", "a", "a", "none", "none"},
	},
	{
		Name: "a map of the same files and another environment is the nearest, and none of the tree",
		Do:   saved(mapOf(moved, "moved")),
		See:  ofRoot,
		Want: []string{"moved", "moved", "none", "none", "none"},
	},
	{
		Name: "the map of HEAD is the one saved last, apart from the others",
		Do: func(k testrun.KeptMaps, root, _ string) error {
			return errors.Join(k.SaveHead(root, mapOf(now, "old")), k.SaveHead(root, mapOf(far, "new")))
		},
		See:  ofRoot,
		Want: []string{"none", "none", "none", "new", "none"},
	},
	{
		Name: "the map of the last green is the one saved last, apart from the others",
		Do: func(k testrun.KeptMaps, root, _ string) error {
			return errors.Join(k.SaveLastGreen(root, mapOf(now, "old")), k.SaveLastGreen(root, mapOf(far, "new")))
		},
		See:  ofRoot,
		Want: []string{"none", "none", "none", "none", "new"},
	},
	{
		Name: "after the drop there is no map of the last green, and the others stay",
		Do: func(k testrun.KeptMaps, root, _ string) error {
			c := mapOf(now, "a")
			err := errors.Join(k.Save(root, c), k.SaveHead(root, c), k.SaveLastGreen(root, c), k.SaveProven(root, c))
			k.DropLastGreen(root)
			return err
		},
		See:  ofRoot,
		Want: []string{"a", "a", "a", "a", "none", "a"},
	},
	{
		Name: "another root keeps its map of the last green after the drop",
		Do: func(k testrun.KeptMaps, root, other string) error {
			err := k.SaveLastGreen(other, mapOf(now, "a"))
			k.DropLastGreen(root)
			return err
		},
		See:  ofOther,
		Want: []string{"none", "none", "none", "none", "a"},
	},
	{
		Name: "the proven maps come newest first, one for each tree, apart from the others",
		Do: func(k testrun.KeptMaps, root, _ string) error {
			return errors.Join(
				k.SaveProven(root, mapOf(now, "old")),
				k.SaveProven(root, mapOf(far, "far")),
				k.SaveProven(root, mapOf(now, "new")),
			)
		},
		See:  ofRoot,
		Want: []string{"none", "none", "none", "none", "none", "new", "far"},
	},
	{
		Name:    "a clone sees the saved and the proven maps of another one, and has its own latest map",
		Project: "p",
		Do: func(k testrun.KeptMaps, root, other string) error {
			c := mapOf(now, "a")
			return errors.Join(
				k.Save(other, c), k.SaveProven(other, c), k.SaveHead(other, c), k.SaveLastGreen(other, c),
				k.Save(root, mapOf(far, "b")),
			)
		},
		See:  ofRoot,
		Want: []string{"b", "a", "a", "none", "none", "a"},
	},
	{
		Name:    "a clone that saved nothing has no latest map",
		Project: "p",
		Do:      saved(mapOf(now, "a")),
		See:     ofOther,
		Want:    []string{"none", "a", "a", "none", "none"},
	},
	{
		Name:    "the saves of a clone leave the maps of another one, also of the same tree",
		Project: "p",
		Do: func(k testrun.KeptMaps, root, other string) error {
			return errors.Join(
				k.Save(other, mapOf(now, "a")), k.SaveProven(other, mapOf(now, "a")),
				k.Save(root, mapOf(now, "b")), k.SaveProven(root, mapOf(now, "b")),
				k.Save(root, mapOf(far, "c")), k.SaveProven(root, mapOf(far, "c")),
			)
		},
		See:  ofOther,
		Want: []string{"a", "b", "b", "none", "none", "c", "b", "a"},
	},
	{
		Name:    "a map of another clone in another environment is not the nearest",
		Project: "p",
		Do: func(k testrun.KeptMaps, root, other string) error {
			return errors.Join(k.Save(other, mapOf(moved, "moved")), k.SaveProven(other, mapOf(moved, "moved")), k.Save(root, mapOf(far, "far")))
		},
		See: func(k testrun.KeptMaps, root, _ string) []string {
			return append(nearestProven(k, root), nameOf(k.Nearest(root, now)))
		},
		Want: []string{"far"},
	},
	{
		Name:    "the three nearest proven maps of two clones come newest first",
		Project: "p",
		Do: func(k testrun.KeptMaps, root, other string) error {
			return errors.Join(
				k.SaveProven(root, mapOf(near, "a near")), k.SaveProven(root, mapOf(now, "a now")),
				k.SaveProven(other, mapOf(near, "b near")), k.SaveProven(other, mapOf(tied, "b tied")), k.SaveProven(other, mapOf(far, "b far")),
			)
		},
		See:  func(k testrun.KeptMaps, root, _ string) []string { return nearestProven(k, root) },
		Want: []string{"b tied", "b near", "a now"},
	},
	{
		Name:    "the nearest maps say whether the clone that asks saved them",
		Project: "p",
		Do: func(k testrun.KeptMaps, root, other string) error {
			return errors.Join(
				k.Save(root, mapOf(now, "a")), k.SaveProven(root, mapOf(now, "a")),
				k.Save(other, mapOf(far, "b")), k.SaveProven(other, mapOf(far, "b")),
			)
		},
		See: func(k testrun.KeptMaps, root, _ string) (whose []string) {
			own, _ := k.Nearest(root, now)
			theirs, _ := k.Nearest(root, far)
			for _, c := range append([]covermap.Taken{own, theirs}, k.NearestProven(root, now)...) {
				whose = append(whose, fmt.Sprint(append(c.SavedBy.Field(), nameOf(c, true))...))
			}
			return whose
		},
		Want: []string{"cloneowna", "cloneotherb", "cloneotherb", "cloneowna"},
	},
	{
		Name: "the nearest proven maps of a root on its own are its proven maps",
		Do: func(k testrun.KeptMaps, root, other string) error {
			return errors.Join(k.SaveProven(root, mapOf(now, "now")), k.SaveProven(root, mapOf(far, "far")), k.SaveProven(other, mapOf(now, "other")))
		},
		See:  func(k testrun.KeptMaps, root, _ string) []string { return nearestProven(k, root) },
		Want: []string{"far", "now"},
	},
	{
		Name:    "an own proven map of another environment is not among the nearest",
		Project: "p",
		Do: func(k testrun.KeptMaps, root, other string) error {
			return errors.Join(k.SaveProven(other, mapOf(far, "far")), k.SaveProven(root, mapOf(moved, "moved")))
		},
		See:  func(k testrun.KeptMaps, root, _ string) []string { return nearestProven(k, root) },
		Want: []string{"far"},
	},
	{
		Name: "a change of an answer leaves the kept map",
		Do: func(k testrun.KeptMaps, root, _ string) error {
			c := mapOf(now, "a")
			err := errors.Join(k.Save(root, c), k.SaveHead(root, c), k.SaveLastGreen(root, c), k.SaveProven(root, c))
			c.TestPackages[0] = "changed after the save"
			got := k.Proven(root)
			for _, ask := range []func() (covermap.Taken, bool){
				func() (covermap.Taken, bool) { return k.Latest(root) },
				func() (covermap.Taken, bool) { return k.Nearest(root, now) },
				func() (covermap.Taken, bool) { return k.Of(root, now) },
				func() (covermap.Taken, bool) { return k.Head(root) },
				func() (covermap.Taken, bool) { return k.LastGreen(root) },
			} {
				if a, ok := ask(); ok {
					got = append(got, a)
				}
			}
			for _, a := range got {
				a.TestPackages[0] = "changed after the answer"
			}
			return err
		},
		See:  ofRoot,
		Want: []string{"a", "a", "a", "a", "a", "a"},
	},
}
