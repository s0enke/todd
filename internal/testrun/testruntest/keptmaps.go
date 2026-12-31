package testruntest

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/savedby"
)

// KeptMaps is the store of kept maps in memory (#1726). Its zero value has no
// map; it reads no disk, and it never drops an old map, which a store may do
// (testrun.KeptMaps).
type KeptMaps struct {
	// Project is the one whose clones share the saved and the proven maps
	// (#2081); with "" each root has its own.
	Project string
	maps    map[slot][]kept // newest first
}

// slot is one kind of map of the project at root.
type slot struct{ root, kind string }

// kept is a map and the root of the clone that saved it.
type kept struct {
	covermap.Taken
	clone string
}

// shared is the slot of the kind that the clone at root shares.
func (k *KeptMaps) shared(root, kind string) slot {
	if k.Project != "" {
		root = "project " + k.Project
	}
	return slot{root, kind}
}

// usable are copies of the maps of s that can answer for now in the clone at
// root: its own, and those of another clone in the same environment. Each says
// whose it is (#2084).
func (k *KeptMaps) usable(s slot, root string, now covermap.Tree) (maps []covermap.Taken) {
	for _, m := range k.maps[s] {
		if m.clone == root || m.Tree.Environment == now.Environment {
			c := copied(m.Taken)
			c.SavedBy = savedby.Of(m.clone, root)
			maps = append(maps, c)
		}
	}
	return maps
}

// nearer compares two maps by how many files of their trees differ from now.
func nearer(now covermap.Tree) func(a, b covermap.Taken) int {
	return func(a, b covermap.Taken) int {
		return cmp.Compare(covermap.Differing(a.Tree.Files, now.Files), covermap.Differing(b.Tree.Files, now.Files))
	}
}

func (k *KeptMaps) Latest(root string) (covermap.Taken, bool) {
	return k.first(k.shared(root, "saved"), root)
}

func (k *KeptMaps) Nearest(root string, now covermap.Tree) (c covermap.Taken, ok bool) {
	maps := k.usable(k.shared(root, "saved"), root, now)
	if len(maps) == 0 {
		return c, false
	}
	return slices.MinFunc(maps, nearer(now)), true // the first of the least ones: the newest
}

func (k *KeptMaps) Of(root string, now covermap.Tree) (covermap.Taken, bool) {
	for _, c := range k.usable(k.shared(root, "saved"), root, now) {
		if covermap.Differing(c.Tree.Files, now.Files) == 0 && c.Tree.Environment == now.Environment {
			return c, true
		}
	}
	return covermap.Taken{}, false
}

func (k *KeptMaps) Save(root string, c covermap.Taken) error {
	return k.add(k.shared(root, "saved"), root, c)
}

func (k *KeptMaps) Proven(root string) (proven []covermap.Taken) {
	for _, m := range k.maps[k.shared(root, "proven")] {
		proven = append(proven, copied(m.Taken))
	}
	return proven
}

func (k *KeptMaps) NearestProven(root string, now covermap.Tree) (proven []covermap.Taken) {
	maps := slices.DeleteFunc(k.usable(k.shared(root, "proven"), root, now), func(c covermap.Taken) bool {
		return c.Tree.Environment != now.Environment
	})
	near := make([]int, len(maps)) // places in maps
	for i := range near {
		near[i] = i
	}
	slices.SortStableFunc(near, func(a, b int) int { return nearer(now)(maps[a], maps[b]) })
	near = near[:min(3, len(near))]
	slices.Sort(near) // newest first
	for _, i := range near {
		proven = append(proven, maps[i])
	}
	return proven
}

func (k *KeptMaps) SaveProven(root string, c covermap.Taken) error {
	return k.add(k.shared(root, "proven"), root, c)
}

func (k *KeptMaps) Head(root string) (covermap.Taken, bool) {
	return k.first(slot{root, "head"}, root)
}

func (k *KeptMaps) SaveHead(root string, c covermap.Taken) error {
	return k.add(slot{root, "head"}, root, c)
}

func (k *KeptMaps) LastGreen(root string) (covermap.Taken, bool) {
	return k.first(slot{root, "last green"}, root)
}

func (k *KeptMaps) SaveLastGreen(root string, c covermap.Taken) error {
	return k.add(slot{root, "last green"}, root, c)
}

func (k *KeptMaps) DropLastGreen(root string) {
	delete(k.maps, slot{root, "last green"})
}

// add puts c before the maps of s, in place of one of the same files that the
// clone at root saved.
func (k *KeptMaps) add(s slot, root string, c covermap.Taken) error {
	if k.maps == nil {
		k.maps = map[slot][]kept{}
	}
	maps := []kept{{copied(c), root}}
	for _, was := range k.maps[s] {
		if was.clone != root || covermap.Differing(was.Tree.Files, c.Tree.Files) > 0 {
			maps = append(maps, was)
		}
	}
	k.maps[s] = maps
	return nil
}

// first is the newest map of s that the clone at root saved, if there is one.
func (k *KeptMaps) first(s slot, root string) (c covermap.Taken, ok bool) {
	for _, m := range k.maps[s] {
		if m.clone == root {
			return copied(m.Taken), true
		}
	}
	return c, false
}

// copied is c as a file store gives it back: written and read again.
func copied(c covermap.Taken) (again covermap.Taken) {
	b, _ := json.Marshal(c)
	_ = json.Unmarshal(b, &again)
	return again
}
