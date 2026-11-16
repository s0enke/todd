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

// A run of only the tests that ran funcs stops each mutant after pass
// two's limit for every test the package's run can run (Q82, #497):
// TestSub's time counts though only TestAdd ran Add, another package's
// TestOther's does not.
func TestTestsRunningInLimitsByTheRunnableTests(t *testing.T) {
	prod := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": prod})
	ran := func(pkg, test string, elapsed time.Duration, from, to int) lang.Unit {
		return lang.Unit{Package: pkg, Test: test, Elapsed: elapsed, Ran: []lang.Block{{File: "calc.go", From: from, To: to}}}
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": ".", "example.com/calc/other": "other"},
		Units: []lang.Unit{
			ran("example.com/calc", "TestAdd", time.Second, 3, 5),
			ran("example.com/calc", "TestSub", 3*time.Second, 7, 9),
			ran("example.com/calc/other", "TestOther", time.Minute, 3, 5),
		},
	}

	got := TestsRunningIn(golang.Go{}, runner.Config{}, cov, root, ".", "calc.go", prod, []string{"Add"})

	r, ok := got.(running)
	if want := runner.Limit(4 * time.Second); !ok || r.limit != want || !slices.Equal(r.tests, []string{"TestAdd"}) {
		t.Errorf("got %#v, want a run of only TestAdd stopped after %s", got, want)
	}
}
