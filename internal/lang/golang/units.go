package golang

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed units/main.go
var unitsSrc []byte

// Units runs the embedded units helper: each top-level test alone with
// coverage, binaries it builds included. Only these units, if only is not
// nil: the helper reads them from .todd-units/only.json.
func (Go) Units(timeout string, only []lang.Unit) *lang.Analysis {
	const file = ".todd-units/main.go"
	a := &lang.Analysis{
		Files: map[string][]byte{file: unitsSrc},
		Argv:  trimpath("go", "run", "./"+file, timeout),
	}
	if only != nil {
		var names []struct{ Package, Test string }
		for _, u := range only {
			names = append(names, struct{ Package, Test string }{u.Package, u.Test})
		}
		b, _ := json.Marshal(names) // strings only: cannot fail
		a.Files[".todd-units/only.json"] = b
	}
	return a
}

// ParseUnits reads the helper's JSON.
func (Go) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	var m lang.CoverageMap
	err := json.Unmarshal(stdout, &m)
	return m, err
}

// UnitsCommand is TestCommand for only these tests and data sets. Go matches
// -run level by level ("/"), so each level allows the names any unit has
// there, up to the shortest data set's depth. Extra tests may run (a test of the
// same name in another listed package, a data set of the same name in
// another test, all data sets below that depth), which only costs time.
func (Go) UnitsCommand(timeout string, units []lang.Unit) []string {
	var pkgs []string
	var levels [][]string
	for _, u := range units {
		pkgs = append(pkgs, u.Package)
		levels = append(levels, strings.Split(u.Test, "/"))
	}
	// A top-level unit has no data sets (else it would be them): deeper
	// levels cut nothing from it, so only data sets set the depth.
	depth := 1
	for _, l := range levels {
		if len(l) > 1 && (depth == 1 || len(l) < depth) {
			depth = len(l)
		}
	}
	parts := make([]string, depth)
	for i := range parts {
		var names []string
		for _, l := range levels {
			if i < len(l) {
				names = append(names, regexp.QuoteMeta(l[i]))
			}
		}
		slices.Sort(names)
		parts[i] = "^(" + strings.Join(slices.Compact(names), "|") + ")$"
	}
	slices.Sort(pkgs)
	run := strings.Join(parts, "/")
	argv := []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout, "-run", run}
	return append(argv, slices.Compact(pkgs)...)
}

// NamedTestsCommand is TestCommand for only the tests of these names.
func (Go) NamedTestsCommand(timeout string, tests []string) []string {
	run := "^(" + strings.Join(tests, "|") + ")$"
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout, "-run", run, "./..."}
}
