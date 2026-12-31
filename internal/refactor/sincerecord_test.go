package refactor

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production file an earlier cycle changed, as the last green has it,
// leaves a test edit's tree test-only (#559): before the edit, the
// package's tests run by name, not the whole result.
func TestOfTestOnlySinceTheRecord(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	changed := toyCalc + "# changed in an earlier cycle\n"
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), changed)
	r, _ := base.Next(toy.Toy{}, base.Record{}, map[string]string{"calc.toy": changed, "calc_test.toy": toyTests}, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	k := toyScripted{named: toyGreen, log: filepath.Join(t.TempDir(), "runs")}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Base = "HEAD"

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, cfg, root, "calc_test.toy", toyTests+"test_more() {\n\t:\n}\n", judge.State{Result: lang.Green}, nil)

	if ran := runs(t, k.log); got.Verdict != "allow" || got.Cause != "refactor" || !slices.Equal(ran, []string{"named+test_add+test_sub"}) {
		t.Errorf("got %s %q (%s), runs %v; want allow refactor, runs [named+test_add+test_sub]", got.Verdict, got.Cause, got.Reason, ran)
	}
}
