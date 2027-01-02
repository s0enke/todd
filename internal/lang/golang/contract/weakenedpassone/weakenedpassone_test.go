// Package weakenedpassone holds the contract of weakened's pass-one wiring
// on Go (#1148). It is its own package so its first-test-file edit takes
// todd's fast path (#139, Q56), as passone's does.
package weakenedpassone

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/weakened"
)

// A weakened test takes its mutants through pass one (#1148): the coverage
// map's Packages value for a package below the root ("calc") is the dir of
// its mutants' files, so every pass-one run is of calc, the helper names
// every mutant it took, and the weakened TestAdd still loses Add's catch.
func TestWeakenedTakesPassOne(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc/calc_test.go": test,
	})
	heard := &domaineventtest.Memory{}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
	c.Base, c.Events = "HEAD", heard
	weak := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{"example.com/calc/calc", "TestAdd"}: true}}

	_, _, lost, problem := weakened.OfLost(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, root, "calc/calc_test.go", weak, after)

	if problem != "" || len(lost) == 0 {
		t.Fatalf("lost %v, problem %q; want Add's mutants lost", lost, problem)
	}
	n, killed := 0, 0
	for _, e := range heard.Events() {
		caught, ok := e.(domainevent.PassOneCaught)
		if !ok {
			continue
		}
		n++
		if caught.Package != "calc" || caught.Fallback != 0 || caught.Problem != "" {
			t.Errorf("pass 1 caught %+v; want package calc, no fallback, no problem", caught)
		}
		killed += caught.Killed
	}
	if n == 0 || killed == 0 {
		t.Errorf("%d times pass 1 caught, %v killed; want a run of calc that kills", n, killed)
	}
}
