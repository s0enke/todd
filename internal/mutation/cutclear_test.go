package mutation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// dirCutPassOne is cutPassOne whose helper runs write their verdicts to
// "vdir", which the test's root holds as a non-empty directory.
type dirCutPassOne struct{ cutPassOne }

func (p dirCutPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return dirCutPassOneRun{p.cutPassOne.PassOneFor(run).(cutPassOneRun)}
}

type dirCutPassOneRun struct{ cutPassOneRun }

func (dirCutPassOneRun) CutFile() string { return "vdir" }

// A verdicts file todd cannot clear before the run fails the run
// (roborev 3001): a verdict in it may be of another run.
func TestReportCutFailsOnAVerdictsFileItCannotClear(t *testing.T) {
	root := caughtInRoot(t)
	if err := os.MkdirAll(filepath.Join(root, "vdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "vdir", "x"), []byte("k m1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	l := dirCutPassOne{cutPassOne{newCaughtPassOne("true")}}

	b, problem := reportCut(git.Adapter{}, l, l.PassOneFor(lang.PassOneRun{}), runner.LoadConfig(), root, ".", nil, nil)

	if b != nil || !strings.Contains(problem, "could not clear the mutation verdicts") {
		t.Errorf("report %q, problem %q; want none and that todd could not clear the verdicts", b, problem)
	}
}
