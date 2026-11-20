package golang

import (
	"slices"
	"testing"
)

// A package of the module that only tests import is test code (#629), and
// so is a package only such a package builds against: no production
// package's build links them. Once a production package imports the helper,
// both are production again. The dirs are relative to the module's.
func TestParseTestPackages(t *testing.T) {
	stream := func(calcDeps string) string {
		return `{"ImportPath": "strings", "Standard": true}
{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": [` + calcDeps + `]}
{"ImportPath": "example.com/calc/fixture", "Dir": "/m/fixture", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["example.com/calc/fixture/seed"]}
{"ImportPath": "example.com/calc/fixture/seed", "Dir": "/m/fixture/seed", "Module": {"Dir": "/m"}, "Match": ["./..."]}
{"ImportPath": "example.com/calc/check", "Dir": "/m/check", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["example.com/calc", ` + calcDeps + `], "XTestImports": ["example.com/calc/fixture"]}
{"ImportPath": "example.com/calc/check [example.com/calc/check.test]", "Dir": "/m/check", "Module": {"Dir": "/m"}, "Match": ["./..."], "ForTest": "example.com/calc/check", "Deps": ["example.com/calc/fixture"]}
{"ImportPath": "example.com/calc/check.test", "Name": "main", "Dir": "/m/check", "Deps": ["example.com/calc/fixture"]}
{"ImportPath": "example.com/calc/cmd/calc", "Name": "main", "Dir": "/m/cmd/calc", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["example.com/calc", "example.com/calc/check", ` + calcDeps + `]}
`
	} // go list's Deps are transitive: what calc builds against, its importers do too
	for _, tc := range []struct {
		name   string
		stdout string
		want   []string
	}{
		{"only tests import it", stream(`"strings"`), []string{"fixture", "fixture/seed"}},
		{"a production package imports it", stream(`"example.com/calc/fixture", "example.com/calc/fixture/seed", "strings"`), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Go{}.ParseTestPackages([]byte(tc.stdout))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A stream that is no JSON is an error, as for ParseDeps.
func TestParseTestPackagesBadStream(t *testing.T) {
	if _, err := (Go{}).ParseTestPackages([]byte(`{"ImportPath": "example.com/calc"`)); err == nil {
		t.Error("got no error")
	}
}
