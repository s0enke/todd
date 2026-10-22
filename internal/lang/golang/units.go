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
		Argv:  []string{"go", "run", "./" + file, timeout},
	}
}

// ParseUnits reads the helper's JSON.
func (Go) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	var m lang.CoverageMap
	err := json.Unmarshal(stdout, &m)
	return m, err
}

// UnitsCommand is TestCommand for only these tests: a test of the same name
// in another listed package runs too, which only costs time.
func (Go) UnitsCommand(timeout string, units []lang.Unit) []string {
	var pkgs, names []string
	for _, u := range units {
		pkgs = append(pkgs, u.Package)
		names = append(names, regexp.QuoteMeta(u.Test))
	}
	slices.Sort(pkgs)
	slices.Sort(names)
	run := "^(" + strings.Join(slices.Compact(names), "|") + ")$"
	argv := []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout, "-run", run}
	return append(argv, slices.Compact(pkgs)...)
}

// NamedTestsCommand is TestCommand for only the tests of these names.
func (Go) NamedTestsCommand(timeout string, tests []string) []string {
	run := "^(" + strings.Join(tests, "|") + ")$"
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout, "-run", run, "./..."}
}
