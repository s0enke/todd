package golang

import (
	"slices"
	"testing"
)

// A package of the module whose non-test files import testing is test code
// (#629), unless it is a main package or a production package builds
// against it. Production is every other package of the module and all they
// build against: a testing helper only another one uses stays test code, a
// package only tests use that does not import testing is production. Once
// a production package imports the helper, it is production again. The dirs
// are relative to the module's.
func TestParseTestPackages(t *testing.T) {
	stream := func(calcDeps string) string {
		return `{"ImportPath": "strings", "Standard": true}
{"ImportPath": "testing", "Standard": true}
{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "Imports": ["strings"], "Deps": [` + calcDeps + `]}
{"ImportPath": "example.com/calc/fixture", "Dir": "/m/fixture", "Module": {"Dir": "/m"}, "Match": ["./..."], "Imports": ["example.com/calc/fixture/seed", "testing"], "Deps": ["example.com/calc/fixture/seed", "testing"]}
{"ImportPath": "example.com/calc/fixture/seed", "Dir": "/m/fixture/seed", "Module": {"Dir": "/m"}, "Match": ["./..."], "Imports": ["testing"], "Deps": ["testing"]}
{"ImportPath": "example.com/calc/plain", "Dir": "/m/plain", "Module": {"Dir": "/m"}, "Match": ["./..."]}
{"ImportPath": "example.com/calc/check", "Dir": "/m/check", "Module": {"Dir": "/m"}, "Match": ["./..."], "Imports": ["example.com/calc"], "Deps": ["example.com/calc", ` + calcDeps + `], "XTestImports": ["example.com/calc/fixture", "example.com/calc/plain", "testing"]}
{"ImportPath": "example.com/calc/check [example.com/calc/check.test]", "Dir": "/m/check", "Module": {"Dir": "/m"}, "Match": ["./..."], "ForTest": "example.com/calc/check", "Imports": ["testing"], "Deps": ["example.com/calc/fixture", "testing"]}
{"ImportPath": "example.com/calc/check.test", "Name": "main", "Dir": "/m/check", "Imports": ["testing"], "Deps": ["example.com/calc/fixture", "testing"]}
{"ImportPath": "example.com/calc/cmd/calc", "Name": "main", "Dir": "/m/cmd/calc", "Module": {"Dir": "/m"}, "Match": ["./..."], "Imports": ["example.com/calc/check", "testing"], "Deps": ["example.com/calc", "example.com/calc/check", "testing", ` + calcDeps + `]}
`
	} // go list's Deps are transitive: what calc builds against, its importers do too
	for _, tc := range []struct {
		name   string
		stdout string
		want   []string
	}{
		{"only tests use the testing helpers", stream(`"strings"`), []string{"fixture", "fixture/seed"}},
		{"a production package imports the helper", stream(`"example.com/calc/fixture", "example.com/calc/fixture/seed", "strings", "testing"`), nil},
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
