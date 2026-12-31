package staleness

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// ChangedData are the files changed, added or removed in now that are
// neither production code nor a test file in either tree, sorted.
func ChangedData(was, now covermap.Tree) []string {
	paths := map[string]bool{}
	for p, h := range now.Files {
		if old, ok := was.Files[p]; !ok || old != h {
			paths[p] = true
		}
	}
	for p := range was.Files {
		if _, ok := now.Files[p]; !ok {
			paths[p] = true
		}
	}
	for _, t := range []covermap.Tree{was, now} {
		for p := range t.Shapes {
			delete(paths, p)
		}
		for p := range t.Tests {
			delete(paths, p)
		}
	}
	return slices.Sorted(maps.Keys(paths))
}

// readers are the units of c's map that read the changed file p (#1528),
// and those that may have read every file. A file added or removed changes
// the listing of the nearest dir both trees have; the dirs below it come or
// go with the file.
func readers(c covermap.Taken, now covermap.Tree, p string) (named, all []lang.Unit) {
	gone, listing := flipped(c.Tree, now, p)
	read := func(name string) bool {
		return slices.Contains(gone, name) || strings.HasPrefix(name, p+"/") // p may be a link to a dir
	}
	for _, u := range c.Map.Units {
		switch r := u.Read; {
		case r == nil: // the adapter can't tell
		case r.All:
			all = append(all, u)
		case slices.Contains(r.Dirs, listing) || slices.ContainsFunc(slices.Concat(r.Files, r.Dirs, r.Stats), read):
			named = append(named, u)
		}
	}
	return named, all
}

// Rereads are the units to re-run for the changed data files of now: their
// readers. If each of a test's data sets that says what it read read a file,
// the test's own code did, and may name other data sets now: the test
// re-runs in their place.
func Rereads(c covermap.Taken, now covermap.Tree) map[lang.UnitID]bool {
	perTest := func(units []lang.Unit) map[lang.UnitID]int {
		n := map[lang.UnitID]int{}
		for _, u := range units {
			if u.Read != nil {
				n[lang.UnitID{u.Package, lang.TopTest(u.Test)}]++
			}
		}
		return n
	}
	sets, ids := perTest(c.Map.Units), map[lang.UnitID]bool{}
	for _, p := range ChangedData(c.Tree, now) {
		named, all := readers(c, now, p)
		units := append(named, all...)
		read := perTest(units)
		for _, u := range units {
			id, test := lang.UnitID{u.Package, u.Test}, lang.UnitID{u.Package, lang.TopTest(u.Test)}
			if read[test] == sets[test] {
				id = test
			}
			ids[id] = true
		}
	}
	return ids
}

// flipped are p and the dirs only one of the trees has because of it, and
// the dir whose listing that changes: "" if both trees have p.
func flipped(was, now covermap.Tree, p string) (paths []string, listing string) {
	paths = []string{p}
	_, inOld := was.Files[p]
	_, inNow := now.Files[p]
	if inOld == inNow {
		return paths, ""
	}
	old, is := dirsOf(was), dirsOf(now)
	dir := path.Dir(p)
	for ; !old[dir] || !is[dir]; dir = path.Dir(dir) {
		paths = append(paths, dir)
	}
	return paths, dir
}

// dirsOf are the dirs of t's files, and the root.
func dirsOf(t covermap.Tree) map[string]bool {
	dirs := map[string]bool{".": true}
	for p := range t.Files {
		for dir := path.Dir(p); !dirs[dir]; dir = path.Dir(dir) {
			dirs[dir] = true
		}
	}
	return dirs
}

// embeddingOf are the packages that may embed the data file p, which came or
// went: those that embed, with p under their folder, also if p's own package
// is a nearer one. None for a file both trees have (each unit that embeds it
// reads it, or it is unseen) and for a test file.
func embeddingOf(c covermap.Taken, now covermap.Tree, p string) []string {
	_, inOld := c.Tree.Files[p]
	_, inNow := now.Files[p]
	_, wasTest := c.Tree.Tests[p]
	_, isTest := now.Tests[p]
	if inOld == inNow || wasTest || isTest {
		return nil
	}
	var out []string
	for _, pkg := range c.Map.Embedding {
		if dir := c.Map.Packages[pkg]; dir == "." || strings.HasPrefix(p, dir+"/") {
			out = append(out, pkg)
		}
	}
	return out
}

// readersTold says whether the units that read the changed file p of pkg
// are all that need to run for it. They are not when no unit of pkg read it
// (a reader in another package says nothing about pkg's), when a unit of pkg
// does not say what it read, or when p lies in pkg's own dir: its build may
// read it. For a p that may be embedded, see embeddingOf.
func readersTold(c covermap.Taken, now covermap.Tree, p, pkg string) bool {
	_, wasTest := c.Tree.Tests[p]
	_, isTest := now.Tests[p]
	if wasTest || isTest || c.Map.Packages[pkg] == path.Dir(p) {
		return false
	}
	named, _ := readers(c, now, p)
	own := slices.ContainsFunc(named, func(u lang.Unit) bool { return u.Package == pkg })
	return own && !slices.ContainsFunc(c.Map.Units, func(u lang.Unit) bool { return u.Package == pkg && u.Read == nil })
}
