package base

import (
	"maps"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// GreenMap is the last green's coverage map (Map) with the base it is
// checked against: the one place that says whether the map is its
// record's (#1331). Known gaps:
//   - Moved lets a test pass that is new since the map in a test file the
//     map has: it has no unit in the map (Q111, #1846). Lacks gives it.
//   - Moved lets a test file new since the map pass in a package that holds
//     no changed production file and none of whose units ran one, also if a
//     new test there runs one (Q111).
//   - Moved does not know which tests an edit changes: one of them changed
//     since the map passes if none of its units ran a changed file (Q111).
//   - Against a base that is no record (cycle.Rev), Moved finds no test
//     file new since the map: such a base does not list its files.
//   - Before the first last green, the base is T0 (#560) and the map T0's
//     own (EnsureMap, #1422). If the record is lost and its map is not, that
//     map stays and is checked against T0; refactor's UnchangedSince asks
//     Stale only with a record.
type GreenMap struct {
	covermap.Taken
	held  bool // there is a map
	l     lang.Language
	root  string
	since cycle.Base
}

// MapAgainst is root's map of the last green for a check with c (Map),
// to check against since.
func MapAgainst(kept testrun.KeptMaps, l lang.Language, c runner.Config, root string, since cycle.Base) GreenMap {
	m, ok := Map(kept, l, c, root)
	return GreenMap{Taken: m, held: ok, l: l, root: root, since: since}
}

// MapInStep is MapAgainst for a reader that judges tests by the map: a map
// behind its record (Behind) is mapped again at the last green first
// (LastGreenMapped, #1197), or the problem of that run. With no map it runs
// nothing: Held says so. A file that is behind also after the run (a test
// file that is a link, or one whose content no source gives) leaves the
// map as the run gave it.
func MapInStep(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, since cycle.Base) (GreenMap, string) {
	m := MapAgainst(kept, l, c, root, since)
	behind := m.Behind()
	if behind == "" {
		return m, ""
	}
	start := time.Now()
	problem := LastGreenMapped(kept, vcs, l, c, root)
	c.Emit(domainevent.LastGreenMappedAgain{File: behind, Took: time.Since(start)}) // the condition's cost (#1197)
	return MapAgainst(kept, l, c, root, since), problem
}

// Held says whether there is a map.
func (g GreenMap) Held() bool { return g.held }

// Behind is the first test file of the record, by name, of which the map
// holds another version, or none: a green test edit moved the record and
// left the map (TestEdited, #1197). "" with none, with no map, or against a
// base that is no record.
func (g GreenMap) Behind() string {
	r, _ := g.since.(Record)
	for _, f := range slices.Sorted(maps.Keys(r.Files)) {
		if g.held && g.l.Classify(f) == lang.Test && g.Tree.Files[f] != r.Files[f] {
			return f
		}
	}
	return ""
}

// Stale is the first production file, by name, the map ran at another
// version than the last green's; "" with none. A test file may differ, as a
// green test edit moves the record and not the map (TestEdited, #1315):
// Lacks says which of its tests do. A file the last green does not have
// (e.g. gitignored) is in the map only.
func (g GreenMap) Stale(vcs vcs.VCS) string {
	ran := map[string]bool{}
	for _, u := range g.Map.Units {
		for _, b := range u.Ran {
			ran[b.File] = true
		}
	}
	for _, f := range slices.Sorted(maps.Keys(ran)) {
		if g.l.Classify(f) != lang.Production {
			continue
		}
		if was, err := g.since.File(vcs, g.root, f); err == nil && !g.Tree.Holds(filepath.ToSlash(f), was) {
			return f
		}
	}
	return ""
}

// Lacks are the tests of file (slash-separated) at the last green, by
// name, that the map does not have in that shape.
func (g GreenMap) Lacks(vcs vcs.VCS, file string) []string {
	was, _ := g.since.File(vcs, g.root, file) // not there at the last green: no tests
	named, _ := g.l.Tests(was)
	var lacks []string
	for _, name := range slices.Sorted(maps.Keys(named)) {
		if g.Tree.Tests[file].Tests[name] != named[name] {
			lacks = append(lacks, name)
		}
	}
	return lacks
}

// Moved is the map moved to the tree as it is (#1026), through each
// production file changed since the last green, which must only delete; or
// the problem, if the map is not the last green's where a judgement of
// that change reads it (Stale, unread).
func (g GreenMap) Moved(vcs vcs.VCS) (lang.CoverageMap, string) {
	k, keeper := g.l.(lang.Keeper)
	if !g.held || !keeper {
		return lang.CoverageMap{}, "todd has no map of the last green that it can move through this removal"
	}
	if f := g.Stale(vcs); f != "" {
		return lang.CoverageMap{}, "the last green's map is of another version of " + f
	}
	changed := cycle.ChangedSince(vcs, g.l, g.root, g.since, lang.Production)
	if name := g.unread(vcs, changed); name != "" {
		return lang.CoverageMap{}, "todd has no map of the last green's " + name + " to judge it against (#1315)"
	}
	cov := g.Map
	for _, f := range slices.Sorted(maps.Keys(changed)) {
		was, _ := g.since.File(vcs, g.root, f) // a new file: none, of no hash the map has
		if !g.Tree.Holds(filepath.ToSlash(f), was) {
			return lang.CoverageMap{}, "the last green's map is of another version of " + f
		}
		kept, ok := k.Kept(was, []byte(changed[f]))
		if !ok {
			return lang.CoverageMap{}, f + " has changed by more than deletions since the last green"
		}
		cov = covermap.Kept(cov, filepath.ToSlash(f), kept)
	}
	return cov, ""
}

// unread is the first test a judgement of the changed production files
// (path -> content) needs and the map lacks; "" with none. Of a test file
// the map has, those are the tests with a unit that ran one of them
// (#1382); of one new since the map, each, if its package is one of those
// units' or of the changed files, or one the map can't tell (#1318). That
// package is the one at the file's own dir (testedit.PackageOf): the
// nearest dir above, as covermap.PackageOf gives, may be another package.
// A test with a unit is matched by name only, so a changed test that shares
// its name with one of another package that ran a changed file is unread too.
func (g GreenMap) unread(vcs vcs.VCS, changed map[string]string) string {
	if len(changed) == 0 {
		return ""
	}
	read, pkgs := g.readBy(changed)
	for _, f := range slices.Sorted(maps.Keys(g.Tree.Files)) {
		if was, _ := g.since.File(vcs, g.root, f); g.Tree.Holds(f, was) {
			continue
		}
		for _, name := range g.Lacks(vcs, f) {
			if read[name] {
				return name
			}
		}
	}
	for _, f := range g.newTestFiles() {
		if pkg := testedit.PackageOf(g.Map, f); pkg != "" && !pkgs[pkg] {
			continue
		}
		if lacks := g.Lacks(vcs, f); len(lacks) > 0 {
			return lacks[0]
		}
	}
	return ""
}

// readBy are the top-level tests with a unit, their own or a subtest's, that
// ran one of the changed files (#1848), and the packages of those units and
// of the changed files.
func (g GreenMap) readBy(changed map[string]string) (tests, pkgs map[string]bool) {
	tests, pkgs = map[string]bool{}, map[string]bool{}
	for f := range changed {
		if pkg, ok := covermap.PackageOf(g.Map.Packages, filepath.ToSlash(f)); ok {
			pkgs[pkg] = true
		}
	}
	for _, u := range g.Map.Units {
		for _, b := range u.Ran {
			if _, ok := changed[b.File]; ok {
				tests[lang.TopTest(u.Test)], pkgs[u.Package] = true, true
			}
		}
	}
	return tests, pkgs
}

// newTestFiles are the record's test files the map's tree does not have,
// by name; none if the base is no record.
func (g GreenMap) newTestFiles() []string {
	r, _ := g.since.(Record)
	var files []string
	for _, f := range slices.Sorted(maps.Keys(r.Files)) {
		if _, had := g.Tree.Files[f]; !had && g.l.Classify(f) == lang.Test {
			files = append(files, f)
		}
	}
	return files
}
