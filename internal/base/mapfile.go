package base

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Recorded writes the record of root's tree, with file set to content,
// after v, a verdict of the green gate, which judged every production
// change since the record: an allow moves the record there (Next), and
// beside it the kept coverage map nearest that tree (the gate's run built
// it; a later run may have mapped the last green's tree, #1579) with the
// deps of that tree (Q66, #559). The nearest map may be of another tree;
// Recorded does not check it: a reader that judges a file by the map checks
// its version (MapAgainst, covermap.Tree.Holds, #1331). The map that was
// beside the record goes first. If the store gives no map (also without its
// lock, #2080) or cannot save it, none is there, and the next check builds
// one (EnsureMap). Of a tree that is not the one the check read (Same) it
// writes nothing. It returns v.
func Recorded(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, v judge.Verdict) judge.Verdict {
	if !moved(vcs, l, c, root, file, content, v, true) {
		return v
	}
	kept.DropLastGreen(root) // a reader of the test packages checks no versions (Q104)
	r, _ := Load(root)       // the record moved just now
	if m, ok := kept.Nearest(root, covermap.Tree{Files: r.Files}); ok {
		m.Deps, m.TestPackages = deps(vcs, l, c, root, map[string]string{file: content})
		_ = kept.SaveLastGreen(root, m) // not saved: no map
	}
	return v
}

// TestEdited writes the record of root's tree, with file set to content,
// after v, a test edit's verdict in a check with c: an allowed green one
// moves the record there while no production file differs from it (Next,
// Q86, #559). The map beside the record stays: the latest map may be of
// another tree, and an older map, of its own tree, only finds more stale
// units (and whole packages for a test edit's helpers), never fewer. Of a
// tree that the check may not save (Same) it writes nothing. It returns v.
func TestEdited(vcs vcs.VCS, l Classifier, c runner.Config, root, file, content string, v judge.Verdict) judge.Verdict {
	moved(vcs, l, c, root, file, content, v, false)
	return v
}

// TestEditMoves says whether TestEdited would move the record for v, a
// test edit's verdict, and writes nothing (#1579). It asks Next alone: what
// the record keeps from HEAD (atHead) does not decide a move (#1624).
func TestEditMoves(vcs vcs.VCS, l Classifier, root, file, content string, v judge.Verdict) bool {
	_, moves := nextOf(l, root, DiskFiles(vcs, l, root), file, content, v, false)
	return moves
}

// LastGreenMapped writes, beside the record, the coverage map of root's
// tree as it was at the last green, with that tree's deps (#1579): a green
// test edit moves the record and leaves the map behind (TestEdited). The
// run is the map's own (runwire.MapOf): only the units stale against
// the nearest kept map run. Each changed file is set back as the copy
// (Tree) and UnitsAtBase set it back (LastGreenFile, #1624): a file new
// since is not in that tree, one whose content no source gives stays as
// on disk (roborev 1825, 2077), and a directory new since, or a link to
// one, stays in the copy as on disk (roborev 2086, 2092, 2098). It returns the run's problem; the map then stays.
// An edit's check runs it once (c.LastGreenMap, #1422). A test edit's gate
// may move the record within the check: Recorded then writes a map itself,
// and a later call gets the first run's answer, so a reader checks the map
// (GreenMap).
func LastGreenMapped(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) string {
	return c.LastGreenMap.Do(func() string { return mapLastGreen(kept, vcs, l, c, root) })
}

func mapLastGreen(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) string {
	const noMap = ". If it ends here again, todd has no map of the last green"
	since := For(vcs, l, root, c)
	var changed []string
	if rev, ok := since.(cycle.Rev); ok { // git lists them: a list with a gap maps the tree on disk as the last green's (#2161)
		var err error
		if changed, err = rev.Listed(vcs, root); err != nil {
			return "git could not list the changes since the last green (" + err.Error() + "): run the same step again" + noMap
		}
	} else {
		changed = since.ChangedBy(vcs, root)
	}
	files := map[string]string{}
	for _, f := range changed {
		b, err := LastGreenFile(vcs, root, since, f)
		if problem := Unread(f, err); problem != "" { // left out, the map would be of a tree without it (#2162)
			return problem + noMap
		}
		if err == nil {
			files[f] = string(b)
		} else if fi, serr := os.Stat(filepath.Join(root, f)); !errors.Is(err, ErrNoContent) && (serr != nil || !fi.IsDir()) {
			files[f] = runner.Removed // new since; a directory, or a link to one, stays as on main (roborev 2086, 2092, 2098)
		}
	}
	a, now := runwire.MapOf(kept, vcs, l, c, testrun.MapQ{Root: root, Files: files}) // now: the last green's tree
	if a.Problem != "" {
		return a.Problem
	}
	keptMap, _ := kept.Of(root, now) // the run kept the edges with its map (#2233), if the store let it (#2080)
	m := covermap.Taken{Tree: now, Map: a.Map, Edges: keptMap.Edges, Orders: keptMap.Orders}
	m.Deps, m.TestPackages = deps(vcs, l, c, root, files)
	if err := kept.SaveLastGreen(root, m); err != nil { // the map stays behind (#1197)
		return "todd could not save the last green's map (" + err.Error() + ")"
	}
	return ""
}

// RemovalEndedRun writes the record of root's tree, with file set to
// content, after v, a removal's test edit's verdict: its allowed green end
// is a judged step (#1384). The map beside the record moves with it, from
// cov, the last green's map moved through the removal, with the units the
// judgement read run again: those of the last green's map that ran a
// production file of changed (path -> content now) run with coverage on
// the tree with file set to content (Q91), or are taken with their stored
// pass and fresh entry of the nearest kept map (Q98, #1476). These units
// replace the moved ones in cov, and their tests' shapes are the tree's: each unit of
// the map is the tree's.
// A run with a problem or a failed unit leaves the step a test edit
// (TestEdited), as does a step that is no allowed green end, which runs
// nothing. Of a tree that the check may not save (Same) it writes nothing.
func RemovalEndedRun(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, v judge.Verdict, cov lang.CoverageMap, changed map[string]string) judge.Verdict {
	if v.Verdict != "allow" || v.After != lang.Green.String() {
		return TestEdited(vcs, l, c, root, file, content, v)
	}
	m, _ := Map(kept, l, c, root)
	var read []lang.Unit
	for _, u := range m.Map.Units {
		if slices.ContainsFunc(u.Ran, func(b lang.Block) bool { _, ok := changed[b.File]; return ok }) {
			read = append(read, lang.Unit{Package: u.Package, Test: u.Test})
		}
	}
	files := map[string]string{file: content}
	q := testrun.MapQ{Root: root, Files: files, Also: read}
	a, now := runwire.MapOf(kept, vcs, l, c, q) // now: the tree of this run, with the edit
	ran, problem := a.Ran, a.Problem
	if problem != "" || slices.ContainsFunc(ran, func(u lang.Unit) bool { return u.Failed }) {
		return TestEdited(vcs, l, c, root, file, content, v)
	}
	if !moved(vcs, l, c, root, file, content, v, true) { // an allowed green judged step: it moves, but of another tree than the one on disk (Q157)
		return v
	}
	fresh := map[lang.UnitID]bool{}
	for _, u := range ran {
		fresh[lang.UnitID{u.Package, lang.TopTest(u.Test)}] = true
	}
	tree := boundTree(m, l, now)
	for f, tf := range now.Tests {
		pkg, _ := covermap.PackageOf(cov.Packages, f)
		for name, src := range tf.Tests {
			if fresh[lang.UnitID{pkg, name}] {
				was := tree.Tests[f]
				if bound := tree.Bindings[f]; bound != nil {
					maps.DeleteFunc(bound, func(n string, _ []lang.Binding) bool {
						_, had := was.Tests[n]
						_, has := tf.Tests[n]
						return n == name || had && !has // a deleted test
					})
					if b, ok := now.Bindings[f][name]; ok {
						bound[name] = b
					}
				}
				shapes := map[string]string{}
				maps.Copy(shapes, was.Tests)
				maps.DeleteFunc(shapes, func(n, _ string) bool { _, ok := tf.Tests[n]; return !ok }) // a deleted test
				shapes[name] = src
				was.Tests = shapes
				tree.Tests[f] = was
			}
		}
	}
	takeFiles(m, l, tree, now)
	rerun := cov
	rerun.Units = ran
	m.Map = covermap.Merge(covermap.Forget(cov, read), rerun) // a deleted test ran a deleted line: read forgets it
	m.Tree = tree
	keptMap, _ := kept.Of(root, now) // the run kept the edges with its map (#2233)
	maps.DeleteFunc(m.Orders, func(pkg string, _ []string) bool { return keptMap.Edges[pkg] != m.Edges[pkg] })
	maps.DeleteFunc(m.Edges, func(pkg, hash string) bool { return keptMap.Edges[pkg] != hash })
	// the tree's own listing, never the old map's (#1684)
	m.Deps, m.TestPackages = deps(vcs, l, c, root, map[string]string{file: content})
	_ = kept.SaveLastGreen(root, m) // not saved: the next removal has no map of the last green
	return v
}

// boundTree is a new tree with the tests, the environment and the children of
// the map m, and no files yet. Its bindings, if m has any, are those of now
// for production and of m for the rest.
func boundTree(m covermap.Taken, l lang.Language, now covermap.Tree) covermap.Tree {
	tree := covermap.Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}, Tests: maps.Clone(m.Tree.Tests), Decls: map[string][]lang.Decl{}, Environment: m.Tree.Environment, Children: m.Tree.Children}
	if m.Tree.Bindings != nil {
		tree.Bindings = lang.Bindings{}
		for f, b := range m.Tree.Bindings {
			if l.Classify(f) != lang.Production {
				tree.Bindings[f] = maps.Clone(b)
			}
		}
		for f, b := range now.Bindings {
			if l.Classify(f) == lang.Production {
				tree.Bindings[f] = b
			}
		}
	}
	return tree
}

// takeFiles adds to tree the production files of now and the other files of
// the map m.
func takeFiles(m covermap.Taken, l lang.Language, tree covermap.Tree, now covermap.Tree) {
	for f, h := range m.Tree.Files {
		if l.Classify(f) != lang.Production {
			tree.Files[f] = h
		}
	}
	for f, h := range now.Files {
		if l.Classify(f) == lang.Production {
			tree.Files[f], tree.Shapes[f], tree.Decls[f] = h, now.Shapes[f], now.Decls[f]
		}
	}
}

// moved writes the record of root's tree, with file set to content, if the
// step of v (judged: its gate judged every production change since the
// record) moves it, and says whether it did: false if the write fails, and
// the old record, or T0, is then still there. The record is of the files
// that the check with c read (c.Read; nil: those on disk), and it stays
// unless the check may save that tree (Same, Q157). A record that moves
// names HEAD's commit and keeps what HEAD does not have (atHead, #1624).
func moved(vcs vcs.VCS, l Classifier, c runner.Config, root, file, content string, v judge.Verdict, judged bool) bool {
	files := maps.Clone(c.Read)
	if files == nil {
		files = DiskFiles(vcs, l, root)
	}
	next, moves := nextOf(l, root, files, file, content, v, judged)
	if !moves {
		return false
	}
	next = atHead(vcs, root, next, files)
	next.Base = vcs.UpstreamBase(root)
	if !Same(vcs, l, c, root) { // asked last: the work above takes time too
		return false
	}
	return Save(root, next) == nil
}

// nextOf sets file to content in files, those of root's tree (path ->
// content), and is the record of them after the step of v, and whether that
// step moves it: what TestEditMoves and moved share.
func nextOf(l Classifier, root string, files map[string]string, file, content string, v judge.Verdict, judged bool) (Record, bool) {
	files[filepath.ToSlash(filepath.Clean(file))] = content
	r, _ := Load(root)
	return Next(l, r, files, Step{Allowed: v.Verdict == "allow", Green: v.After == lang.Green.String(), Judged: judged})
}

// onDisk are root's listed files with their content (path -> content).
func onDisk(vcs vcs.VCS, root string, vendor ...string) map[string]string {
	files := map[string]string{}
	for _, name := range listed(vcs, root, vendor...) {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))); err == nil { // a tracked file that is gone is not in the tree
			files[name] = string(b)
		}
	}
	return files
}

// deps is l's dependency tree of root with files set (path -> content)
// and, for a lang.TestPackager, its test packages (#629), from one
// listing; nil if it cannot be listed.
func deps(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (map[string][]string, []string) {
	shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return nil, nil
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, exit, timedOut, err := c.List(shadow, l.DepsCommand())
	d, perr := l.ParseDeps(stdout)
	if err != nil || exit != 0 || timedOut || perr != nil || !Same(vcs, l, c, root) { // the copy may be of another tree than the one read (Q157)
		return nil, nil
	}
	t, ok := l.(lang.TestPackager)
	if !ok {
		return d, nil
	}
	dirs, err := t.ParseTestPackages(stdout) // the stream ParseDeps read
	if err != nil {
		return nil, nil // a failed listing: no deps, so a reader lists again (#1684)
	}
	return d, dirs
}

// Map is the coverage map of the last green, for a check of root with c.
// An edit's check (c.T0) without one has none (#1422): HEAD's is of another
// tree. A check with a commit as its base (#562) then has HEAD's (#194). A
// map is none if another environment than the check's built it
// (runner.MapEnvironment, #1833), as is one from before Layout (#1648).
func Map(kept testrun.KeptMaps, l lang.Language, c runner.Config, root string) (covermap.Taken, bool) {
	environment := runner.MapEnvironment(l, c, root)
	if m, ok := ownMap(kept, environment, root); ok || c.T0 {
		return m, ok
	}
	if m, ok := kept.Head(root); ok && m.Tree.Environment == environment && !preLayout(m.Tree) {
		return m, true
	}
	return covermap.Taken{}, false
}

// ownMap is the map beside the last green, if environment built it (#1833)
// and it is not from before Layout (#1648).
func ownMap(kept testrun.KeptMaps, environment, root string) (covermap.Taken, bool) {
	if m, ok := kept.LastGreen(root); ok && m.Tree.Environment == environment && !preLayout(m.Tree) {
		return m, true
	}
	return covermap.Taken{}, false
}

// EnsureMap builds the map of the last green for an edit's check (c.T0)
// that finds none of its own (#1422): of the record's tree, or T0's before
// the first record (LastGreenMapped). HEAD's map is of another tree and a
// cache, so it is no such map (ADR 0011). A run with a problem writes none.
// A check with a commit as its base (#562) has HEAD's.
func EnsureMap(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) {
	if !c.T0 {
		return
	}
	if _, ok := ownMap(kept, runner.MapEnvironment(l, c, root), root); !ok {
		_ = LastGreenMapped(kept, vcs, l, c, root) // a problem: no map, as Map says
	}
}

// preLayout says whether a function of t has no Layout: t is from before
// Layout, and its map's blocks may be off by a comment edit inside a
// function (#1648). Each adapter gives every function a Layout.
func preLayout(t covermap.Tree) bool {
	for _, s := range t.Shapes {
		for _, f := range s.Funcs {
			if f.Layout == "" {
				return true
			}
		}
	}
	return false
}
