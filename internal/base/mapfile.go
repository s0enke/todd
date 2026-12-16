package base

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The coverage map of the last green lives beside the record: it is too
// big to read on every check that only needs the record.
const mapFile = "last-green-map.json"

// Recorded writes the record of root's tree, with file set to content,
// after v, a verdict of the green gate, which judged every production
// change since the record: an allow moves the record there (Next), and
// beside it the latest coverage map (the gate's run built it) with the
// deps of that tree (Q66, #559). It returns v.
func Recorded(l lang.Language, c runner.Config, root, file, content string, v judge.Verdict) judge.Verdict {
	if !moved(l, root, file, content, v, true) {
		return v
	}
	if m, ok := covcache.Load(root); ok {
		m.Deps, m.TestPackages = deps(l, c, root, file, content)
		_ = covcache.Write(root, mapFile, m) // not saved: HEAD's map, or every test
	}
	return v
}

// TestEdited writes the record of root's tree, with file set to content,
// after v, a test edit's verdict: an allowed green one moves the record
// there while no production file differs from it (Next, Q86, #559). The
// map beside the record stays: the latest map may be of another tree, and
// an older map, of its own tree, only finds more stale units (and whole
// packages for a test edit's helpers), never fewer. It returns v.
func TestEdited(l Classifier, root, file, content string, v judge.Verdict) judge.Verdict {
	moved(l, root, file, content, v, false)
	return v
}

// RemovalEnded writes the record of root's tree, with file set to content,
// after v, a removal's test edit's verdict: its allowed green end is a
// judged step (#1384), as the removal check and the weakened-test check
// judged its production change. The map beside the record moves with it:
// cov, the last green's map moved through the removal, without the units
// of the tests it deleted, on the tree's production files; its other files
// stay the last green's, as after a green test edit. It returns v.
func RemovalEnded(l lang.Language, root, file, content string, v judge.Verdict, cov lang.CoverageMap) judge.Verdict {
	if !moved(l, root, file, content, v, true) {
		return v
	}
	now, _ := covcache.Scan(root, l) // an unreadable file: missing, of no version the record has, so no removal moves this map
	tests, _ := l.Tests([]byte(content))
	now.Tests[filepath.ToSlash(filepath.Clean(file))] = covcache.TestFile{Tests: tests} // the tests Gone reads
	m, _ := Map(root)
	tree := covcache.Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}, Tests: m.Tree.Tests, Decls: map[string][]lang.Decl{}, Toolchain: m.Tree.Toolchain}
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
	m.Map = covcache.Forget(cov, covcache.Gone(covcache.Cache{Tree: m.Tree, Map: cov}, now))
	m.Tree = tree
	_ = covcache.Write(root, mapFile, m) // not saved: the next removal has no map of the last green
	return v
}

// RemovalEndedRun is RemovalEnded with the units the judgement read run
// again (#1384): those of the last green's map that ran a production file
// of changed (path -> content now) run with coverage on the tree with file
// set to content (Q91). The fresh units replace the moved ones in cov, and
// their tests' shapes are the tree's: each unit of the map is the tree's.
// A run with a problem or a failed unit leaves the step a test edit
// (TestEdited), as does a step that is no allowed green end, which runs
// nothing.
func RemovalEndedRun(l lang.Language, c runner.Config, root, file, content string, v judge.Verdict, cov lang.CoverageMap, changed map[string]string) judge.Verdict {
	if v.Verdict != "allow" || v.After != lang.Green.String() {
		return TestEdited(l, root, file, content, v)
	}
	m, _ := Map(root)
	var read []lang.Unit
	for _, u := range m.Map.Units {
		if slices.ContainsFunc(u.Ran, func(b lang.Block) bool { _, ok := changed[b.File]; return ok }) {
			read = append(read, lang.Unit{Package: u.Package, Test: u.Test})
		}
	}
	_, ran, _, problem := runner.CoverageRun(l, c, root, map[string]string{file: content}, read, false)
	if problem != "" || slices.ContainsFunc(ran, func(u lang.Unit) bool { return u.Failed }) {
		return TestEdited(l, root, file, content, v)
	}
	moved(l, root, file, content, v, true) // an allowed green judged step: it moves
	now, _ := covcache.Scan(root, l)       // an unreadable file: missing, of no version the record has, so no removal moves this map
	tests, _ := l.Tests([]byte(content))
	now.Tests[filepath.ToSlash(filepath.Clean(file))] = covcache.TestFile{Tests: tests}
	fresh := map[lang.UnitID]bool{}
	for _, u := range ran {
		fresh[lang.UnitID{u.Package, lang.TopTest(u.Test)}] = true
	}
	tree := covcache.Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}, Tests: maps.Clone(m.Tree.Tests), Decls: map[string][]lang.Decl{}, Toolchain: m.Tree.Toolchain}
	for f, tf := range now.Tests {
		pkg, _ := covcache.PackageOf(cov.Packages, f)
		for name, src := range tf.Tests {
			if fresh[lang.UnitID{pkg, name}] {
				was := tree.Tests[f]
				shapes := map[string]string{}
				maps.Copy(shapes, was.Tests)
				maps.DeleteFunc(shapes, func(n, _ string) bool { _, ok := tf.Tests[n]; return !ok }) // a deleted test
				shapes[name] = src
				was.Tests = shapes
				tree.Tests[f] = was
			}
		}
	}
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
	m.Map = covcache.Merge(covcache.Forget(cov, read), lang.CoverageMap{Unseen: cov.Unseen, Packages: cov.Packages, Units: ran}) // a deleted test ran a deleted line: read forgets it
	m.Tree = tree
	_ = covcache.Write(root, mapFile, m) // not saved: the next removal has no map of the last green
	return v
}

// moved writes the record of root's tree, with file set to content, if the
// step of v (judged: its gate judged every production change since the
// record) moves it, and says whether it did.
func moved(l Classifier, root, file, content string, v judge.Verdict, judged bool) bool {
	files := onDisk(root, vendorOf(l)...)
	files[filepath.ToSlash(filepath.Clean(file))] = content
	r, _ := Load(root)
	next, moves := Next(l, r, files, Step{Allowed: v.Verdict == "allow", Green: v.After == lang.Green.String(), Judged: judged})
	if moves {
		next.Base = upstreamBase(root)
		_ = Save(root, next) // not saved: the next check is a first run
	}
	return moves
}

// onDisk are root's listed files with their content (path -> content).
func onDisk(root string, vendor ...string) map[string]string {
	files := map[string]string{}
	for _, name := range listed(root, vendor...) {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))); err == nil { // a tracked file that is gone is not in the tree
			files[name] = string(b)
		}
	}
	return files
}

// deps is l's dependency tree of root with file set to content and, for a
// lang.TestPackager, its test packages (#629), from one listing; nil if it
// cannot be listed.
func deps(l lang.Language, c runner.Config, root, file, content string) (map[string][]string, []string) {
	shadow, problem := runner.ShadowWith(root, map[string]string{file: content}, runner.VendorOf(l)...)
	if problem != "" {
		return nil, nil
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, _, _, err := c.Run(shadow, c.TestTimeout, l.DepsCommand())
	d, perr := l.ParseDeps(stdout)
	if err != nil || perr != nil {
		return nil, nil
	}
	t, ok := l.(lang.TestPackager)
	if !ok {
		return d, nil
	}
	dirs, _ := t.ParseTestPackages(stdout) // the stream ParseDeps read: none if it does not parse
	return d, dirs
}

// Map is the coverage map of the last green; without one, HEAD's (#194).
func Map(root string) (covcache.Cache, bool) {
	if m, ok := covcache.Read[covcache.Cache](root, mapFile); ok {
		return m, true
	}
	return covcache.LoadHead(root)
}
