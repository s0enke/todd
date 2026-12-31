package testruntest

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/s0enke/todd/internal/covermap"
)

// KeptMaps is the store of kept maps in memory (#1726). Its zero value has no
// map; it reads no disk, and it never drops an old map, which a store may do
// (testrun.KeptMaps).
type KeptMaps struct {
	maps map[slot][]covermap.Taken // newest first
}

// slot is one kind of map of the project at root.
type slot struct{ root, kind string }

func (k *KeptMaps) Latest(root string) (covermap.Taken, bool) {
	return first(k.maps[slot{root, "saved"}])
}

func (k *KeptMaps) Nearest(root string, now covermap.Tree) (c covermap.Taken, ok bool) {
	kept := k.maps[slot{root, "saved"}]
	if len(kept) == 0 {
		return c, false
	}
	// The first of the least ones: the newest.
	return copied(slices.MinFunc(kept, func(a, b covermap.Taken) int {
		return cmp.Compare(covermap.Differing(a.Tree.Files, now.Files), covermap.Differing(b.Tree.Files, now.Files))
	})), true
}

func (k *KeptMaps) Of(root string, now covermap.Tree) (covermap.Taken, bool) {
	c, ok := k.Nearest(root, now)
	if !ok || covermap.Differing(c.Tree.Files, now.Files) > 0 || c.Tree.Environment != now.Environment {
		return covermap.Taken{}, false
	}
	return c, true
}

func (k *KeptMaps) Save(root string, c covermap.Taken) error {
	return k.add(slot{root, "saved"}, c)
}

func (k *KeptMaps) Proven(root string) (proven []covermap.Taken) {
	for _, c := range k.maps[slot{root, "proven"}] {
		proven = append(proven, copied(c))
	}
	return proven
}

func (k *KeptMaps) SaveProven(root string, c covermap.Taken) error {
	return k.add(slot{root, "proven"}, c)
}

func (k *KeptMaps) Head(root string) (covermap.Taken, bool) {
	return first(k.maps[slot{root, "head"}])
}

func (k *KeptMaps) SaveHead(root string, c covermap.Taken) error {
	return k.add(slot{root, "head"}, c)
}

func (k *KeptMaps) LastGreen(root string) (covermap.Taken, bool) {
	return first(k.maps[slot{root, "last green"}])
}

func (k *KeptMaps) SaveLastGreen(root string, c covermap.Taken) error {
	return k.add(slot{root, "last green"}, c)
}

func (k *KeptMaps) DropLastGreen(root string) {
	delete(k.maps, slot{root, "last green"})
}

// add puts c before the maps of s, in place of one of the same files.
func (k *KeptMaps) add(s slot, c covermap.Taken) error {
	if k.maps == nil {
		k.maps = map[slot][]covermap.Taken{}
	}
	kept := []covermap.Taken{copied(c)}
	for _, was := range k.maps[s] {
		if covermap.Differing(was.Tree.Files, c.Tree.Files) > 0 {
			kept = append(kept, was)
		}
	}
	k.maps[s] = kept
	return nil
}

// first is the newest map of kept, if there is one.
func first(kept []covermap.Taken) (c covermap.Taken, ok bool) {
	if len(kept) == 0 {
		return c, false
	}
	return copied(kept[0]), true
}

// copied is c as a file store gives it back: written and read again.
func copied(c covermap.Taken) (again covermap.Taken) {
	b, _ := json.Marshal(c)
	_ = json.Unmarshal(b, &again)
	return again
}
