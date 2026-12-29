package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// PassOneBy chooses for a package's functions once whatever their order in
// the target (#1362): SetBy asks For with them sorted, and a whole-package
// choice is logged once.
func TestPassOneByChoosesOnceForUnsortedFuncs(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": "test_add() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Exec: runner.Exec{Metrics: metrics}}
	targets := map[string]cycle.Target{".": {Funcs: []string{"sub", "add"}}}
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, c, root, nil, SelectionFacts{})

	PassOneBy(git.Adapter{}, targets, toy.Toy{}, s, c, root, nil, func(lang.Mutant) bool { return true })

	b, _ := os.ReadFile(metrics)
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var rec map[string]any
		if json.Unmarshal([]byte(l), &rec) == nil && rec["msg"] == "selection" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d selection lines, want one", n)
	}
}
