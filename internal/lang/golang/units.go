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
// -run level by level ("/"), so one pattern for units of different depths
// runs more than they are (#183): the top-level units share one go test,
// each test with data sets gets its own, cut at its shallowest data set.
// The patterns are arguments of the script, never quoted into it. Extra
// tests may still run (a test of the same name in another listed package,
// data sets below a cut), which only costs time.
func (Go) UnitsCommand(timeout string, units []lang.Unit) []string {
	var pkgs []string
	groups := map[string][][]string{} // test with data sets -> their levels; "" -> top-level units
	for _, u := range units {
		pkgs = append(pkgs, u.Package)
		l := strings.Split(u.Test, "/")
		key := ""
		if len(l) > 1 {
			key = l[0]
		}
		groups[key] = append(groups[key], l)
	}
	var runs []string
	for _, levels := range groups {
		runs = append(runs, levelPattern(levels))
	}
	slices.Sort(runs)
	slices.Sort(pkgs)
	script := `st=0; for r; do go test -json -trimpath -count=1 -timeout ` + timeout + ` -run "$r" ` +
		strings.Join(slices.Compact(pkgs), " ") + ` || st=$?; done; exit $st`
	return append([]string{"sh", "-c", script, "sh"}, runs...)
}

// levelPattern is a -run pattern for these test names (split at "/"): each
// level allows the names any of them has there, down to the shallowest.
func levelPattern(levels [][]string) string {
	depth := len(levels[0])
	for _, l := range levels {
		depth = min(depth, len(l))
	}
	parts := make([]string, depth)
	for i := range parts {
		var names []string
		for _, l := range levels {
			names = append(names, regexp.QuoteMeta(l[i]))
		}
		slices.Sort(names)
		parts[i] = "^(" + strings.Join(slices.Compact(names), "|") + ")$"
	}
	return strings.Join(parts, "/")
}

// NamedTestsCommand is TestCommand for only the tests of these names.
func (Go) NamedTestsCommand(timeout string, tests []string) []string {
	run := "^(" + strings.Join(tests, "|") + ")$"
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout, "-run", run, "./..."}
}
