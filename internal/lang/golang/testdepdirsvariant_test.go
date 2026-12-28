package golang

import "testing"

// A linked package that go list names only as its build for the test has no
// entry of its own (#1913): what it embeds is not known, so the reach is nil.
func TestTestDepDirsOfAPackageListedOnlyForItsTest(t *testing.T) {
	stdout := []byte(`{"ImportPath": "m/calc", "Dir": "/m/calc", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"], "XTestImports": ["n/h"]}
{"ImportPath": "n/h [m/calc.test]", "ForTest": "m/calc", "Dir": "/m/n/h", "Module": {"Dir": "/m/n"}, "GoFiles": ["h.go"], "EmbedFiles": ["prog/main.go"], "Deps": ["m/calc [m/calc.test]"]}
{"ImportPath": "m/calc.test", "Dir": "/m/calc", "Module": {"Dir": "/m"}, "Deps": ["n/h [m/calc.test]"]}
`)

	got, err := Go{}.TestDepDirs(stdout, "calc")

	if err != nil || got != nil {
		t.Errorf("TestDepDirs(calc) = %#v, %v; want nil, unknown", got, err)
	}
}
