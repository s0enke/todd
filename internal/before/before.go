// Package before runs the tests of the code that a test edit is compared with:
// the tree before the edit, and the last green. It runs no mutants.
package before

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// BeforeResult is the tests' result before a test edit in package pkg.
func BeforeResult(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, pkg string) (lang.Result, string, string) {
	before := lang.Green
	var cause, problem string
	since := base.For(vcs, l, root, c) // the last green (Q86, #559), else T0 (#560)
	if result.TestOnly(vcs, l, root, since, nil) {
		// The package's tests, old version: they include the dirty tests and
		// are what the mutants run, so they also time the per-mutant timeout.
		var names []string
		names, problem = PackageTests(l, root, pkg)
		names = append(names, result.DirtyTests(vcs, l, root, since, nil)...)
		switch {
		case problem != "":
		case len(names) == 0: // no affected test: green without a run
		default:
			before, cause, problem = runner.NamedByUnits(vcs, l, c, root, nil, names, func() map[string][]lang.UnitID { return unitsOnDisk(kept, vcs, l, c, root) })
		}
	} else {
		before, cause, problem = result.Of(kept, vcs, l, c, root, nil)
	}
	return before, cause, problem
}

// unitsOnDisk are the units of each test name in root's tree (#1077): every
// test file that declares the name, in the package the coverage map has for
// the file's dir. A dir the map does not know, or no map, gives package "",
// of which no result is stored, so the name runs. None if a file cannot be
// read: it may declare any name. None too for a language without a list of
// its test files (PHP): there a class can inherit a test no file of it
// declares.
func unitsOnDisk(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) map[string][]lang.UnitID {
	tree, err := staleness.Scan(vcs, root, l)
	if _, ok := l.(lang.BuiltTestFileser); !ok || err != nil {
		return nil
	}
	m, _ := base.Map(kept, l, c, root)
	units := map[string][]lang.UnitID{}
	for f := range tree.Files {
		if l.Classify(f) != lang.Test {
			continue
		}
		read, ok := tree.Tests[f]
		if !ok {
			return nil
		}
		pkg := testedit.PackageOf(m.Map, f)
		for name := range read.Tests {
			units[name] = append(units[name], lang.UnitID{pkg, name})
		}
	}
	return units
}

// PackageTests names the tests in the test files of the package in dir
// (relative to root), as they are on disk.
func PackageTests(l lang.Language, root, dir string) ([]string, string) {
	entries, err := testedit.PackageEntries(root, dir)
	if err != nil {
		return nil, "todd could not list the package " + dir + " (" + err.Error() + ")"
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || l.Classify(e.Name()) != lang.Test {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, dir, e.Name()))
		if err != nil {
			return nil, "todd could not read " + e.Name() + " (" + err.Error() + ")"
		}
		tests, err := l.Tests(src)
		if err != nil {
			return nil, "todd could not read the tests in " + e.Name() + " (" + err.Error() + ")"
		}
		names = slices.AppendSeq(names, maps.Keys(tests))
	}
	return names, ""
}
