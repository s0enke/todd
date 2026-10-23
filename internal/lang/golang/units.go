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
// coverage, binaries it builds included.
func (Go) Units(timeout string) *lang.Analysis {
	const file = ".todd-units/main.go"
	return &lang.Analysis{
		Files: map[string][]byte{file: unitsSrc},
		Argv:  trimpath("go", "run", "./"+file, timeout),
	}
}

// ParseUnits reads the helper's JSON.
func (Go) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	var m lang.CoverageMap
	err := json.Unmarshal(stdout, &m)
	return m, err
}

// UnitsCommand is TestCommand for only these tests and data sets. Go matches
// -run level by level ("/"), so each level allows the names any unit has
// there, up to the shortest unit's depth. Extra tests may run (a test of the
// same name in another listed package, a data set of the same name in
// another test, all data sets below that depth), which only costs time.
func (Go) UnitsCommand(timeout string, units []lang.Unit) []string {
	var pkgs []string
	var levels [][]string
	for _, u := range units {
		pkgs = append(pkgs, u.Package)
		levels = append(levels, strings.Split(u.Test, "/"))
	}
	depth := len(slices.MinFunc(levels, func(a, b []string) int { return len(a) - len(b) }))
	parts := make([]string, depth)
	for i := range parts {
		var names []string
		for _, l := range levels {
			names = append(names, regexp.QuoteMeta(l[i]))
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
