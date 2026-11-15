package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The tests a mutation run of Add in package dir "." gets: those of the
// package that ran its Add (TestAdd, by its top-level name; TestBoth, which
// also ran other's Add), and the test the edit adds (TestNew). Not the
// tests that ran only an Add of another dir (TestOther) or of a test file
// (TestHelper), nor those of another package (TestOtherPkg). Map order
// varies per call, so it is asked many times: TestBoth's files come in
// either order.
func TestTestsRunningInPicksTestsThatRanFuncs(t *testing.T) {
	add := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":         "module example.com/calc\n\ngo 1.24\n",
		"calc.go":        add,
		"calc_test.go":   test,
		"helper_test.go": "package calc_test\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"other/other.go": "package other\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
	})
	ran := func(pkg, test string, files ...string) lang.Unit {
		u := lang.Unit{Package: pkg, Test: test, Elapsed: time.Second}
		for _, f := range files {
			u.Ran = append(u.Ran, lang.Block{File: f, From: 3, To: 5})
		}
		return u
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": ".", "example.com/calc/other": "other"},
		Units: []lang.Unit{
			ran("example.com/calc", "TestAdd/sum", "calc.go"),
			ran("example.com/calc", "TestBoth", "other/other.go", "calc.go"),
			ran("example.com/calc", "TestOther", "other/other.go"),
			ran("example.com/calc", "TestHelper", "helper_test.go"),
			ran("example.com/calc/other", "TestOtherPkg", "calc.go"),
		},
	}
	edit := test + "\nfunc TestNew(t *testing.T) {\n\t_ = Add(1, 1)\n}\n"

	for range 32 {
		got := TestsRunningIn(golang.Go{}, runner.Config{}, cov, root, ".", "calc_test.go", edit, []string{"Add"})

		r, ok := got.(running)
		if want := []string{"TestAdd", "TestBoth", "TestNew"}; !ok || !slices.Equal(r.tests, want) {
			t.Fatalf("got %#v, want a run of only %v", got, want)
		}
	}
}
