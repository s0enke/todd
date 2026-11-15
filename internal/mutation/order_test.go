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

// A unit of another package early in the map leaves out only itself: the
// units after it still count.
func TestTestsRunningInSkipsOnlyOtherPackages(t *testing.T) {
	add := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": add})
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": ".", "example.com/calc/other": "other"},
		Units: []lang.Unit{
			{Package: "example.com/calc/other", Test: "TestOther", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}, Elapsed: time.Second},
			{Package: "example.com/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}, Elapsed: time.Second},
		},
	}

	got := TestsRunningIn(golang.Go{}, runner.Config{}, cov, root, ".", "calc.go", add, []string{"Add"})

	if r, ok := got.(running); !ok || !slices.Equal(r.tests, []string{"TestAdd"}) {
		t.Errorf("got %#v, want a run of only TestAdd", got)
	}
}
