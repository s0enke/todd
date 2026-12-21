package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// An adapter with no standing answer lists nothing, even when an edited
// test failed: a failed unit covers every line, but no line stands for a
// declaration without the answer (#855).
func TestDeclarationMutantsNoStandingFailedTest(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "LIMIT=10\n\nadd() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = $((LIMIT - 5)) ]\n}\n",
	})
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Failed: true}}}
	listed := 0

	got, problem := DeclarationMutants(toddignore.VCS, declToy{listed: &listed}, runner.LoadConfig(), root, cov, []string{"."}, ".", []string{"test_add"})

	if got != nil || problem != "" || listed != 0 {
		t.Errorf("got %v (%q), listed %d times; want none, not listed", got, problem, listed)
	}
}
