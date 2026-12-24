package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A verdicts file that came in with the project tree names no mutant of a
// cut run (roborev 3001): only the verdicts this run's helper wrote count, so
// a mutant it names goes to its own run when the helper wrote nothing.
func TestCaughtInPassOneCutReadsNoStaleVerdicts(t *testing.T) {
	root := caughtInRoot(t)
	if err := os.WriteFile(filepath.Join(root, "verdicts"), []byte("k m1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	weak := []lang.Unit{{Package: ".", Test: "test_weak"}}
	c := runner.LoadConfig()
	c.PassOne = true
	c.MutationTimeout = 2 * time.Second
	c.KillGrace = time.Millisecond

	got, problem := caughtWithCPU(git.Adapter{}, cutPassOne{newCaughtPassOne("sleep 30")}, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return weak })

	if problem != "" || !slices.Equal(got, []bool{false}) {
		t.Errorf("caught %v, problem %q; want [false]: m1 to its own run with test_weak", got, problem)
	}
}
