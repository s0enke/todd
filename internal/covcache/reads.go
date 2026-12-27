package covcache

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// changedData are the files changed, added or removed in now that are
// neither production code nor a test file in either tree, sorted.
func changedData(was, now Tree) []string {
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
	for _, t := range []Tree{was, now} {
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
func readers(c Cache, now Tree, p string) (named, all []lang.Unit) {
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

// flipped are p and the dirs only one of the trees has because of it, and
// the dir whose listing that changes: "" if both trees have p.
func flipped(was, now Tree, p string) (paths []string, listing string) {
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
func dirsOf(t Tree) map[string]bool {
	dirs := map[string]bool{".": true}
	for p := range t.Files {
		for dir := path.Dir(p); !dirs[dir]; dir = path.Dir(dir) {
			dirs[dir] = true
		}
	}
	return dirs
}

// readersTold says whether the units that read the changed file p of pkg
// are all that need to run for it. They are not when no unit read it, when
// a unit of pkg does not say what it read, or when pkg's build may read it:
// p lies in pkg's own dir, or came or went where files are embedded.
func readersTold(c Cache, now Tree, p, pkg string) bool {
	_, wasTest := c.Tree.Tests[p]
	_, isTest := now.Tests[p]
	if wasTest || isTest || c.Map.Packages[pkg] == path.Dir(p) {
		return false
	}
	if _, listing := flipped(c.Tree, now, p); listing != "" {
		in := strings.TrimPrefix(listing+"/", "./")
		if slices.ContainsFunc(c.Map.Unseen, func(f string) bool { return strings.HasPrefix(f, in) }) {
			return false
		}
	}
	named, _ := readers(c, now, p)
	return len(named) > 0 && !slices.ContainsFunc(c.Map.Units, func(u lang.Unit) bool { return u.Package == pkg && u.Read == nil })
}
