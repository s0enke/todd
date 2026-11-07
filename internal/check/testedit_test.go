package check

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A test edit only adds tests (Q58, #97) when it keeps every old test and
// everything else in the file, or makes a new file, and adds a test.
func TestAddsTests(t *testing.T) {
	test := func(name string) string { return "\nfunc " + name + "(t *testing.T) {}\n" }
	head := "package calc\n\nimport \"testing\"\n"
	old := head + test("TestAdd")
	for _, c := range []struct {
		name, file, content string
		want                bool
	}{
		{"a test appended", "calc_test.go", old + test("TestSub"), true},
		{"a new file", "sub_test.go", head + test("TestSub"), true},
		{"a blank line only", "calc_test.go", old + "\n", false},
		{"an old test changed too", "calc_test.go", head + "\nfunc TestAdd(t *testing.T) { t.Log() }\n" + test("TestSub"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc_test.go"), old)

			if got := addsTests(golang.Go{}, Config{}, root, c.file, c.content); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// ranTargets are the functions the tests an edit adds ran (#97), not all
// the package's tests.
func TestRanTargetsAddedTests(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n")
	old := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	writeFile(t, filepath.Join(root, "calc_test.go"), old)
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": "."},
		Units: []lang.Unit{
			{Package: "example.com/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "example.com/calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
		},
	}

	targets, _ := ranTargets(golang.Go{}, root, cov, "calc_test.go", old+"\nfunc TestSub(t *testing.T) {}\n")

	if got := targets["."].Funcs; !slices.Equal(got, []string{"Sub"}) {
		t.Errorf("got %v, want [Sub]: the code the added TestSub ran", got)
	}
}
