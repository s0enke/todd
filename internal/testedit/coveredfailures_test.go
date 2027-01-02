package testedit

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// failedCoverage is coverageRun whose run reads as one failed unit that
// printed the run's stdout.
type failedCoverage struct{ coverageRun }

func (failedCoverage) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: ".", Test: "test_add", Lines: []string{string(stdout)}}}
}

// The coverage run of the old tests tells what its failed units printed
// (#802): its failure is a problem, which denies the edit.
func TestCoveredLogsTheRunsFailures(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), addTest)
	c := runner.ConfigFrom(nil)
	c.TestTimeout = 10 * time.Second
	heard := &domaineventtest.Memory{}
	c.Events = heard

	_, _ = Covered(runwire.Broker, git.Adapter{}, failedCoverage{coverageRun{argv: []string{"sh", "-c", "echo ran; exit 3"}, profile: "cover.out"}}, c, root, ".", "calc_test.toy", reworded)

	var got []string
	for _, e := range heard.Events() {
		if failed, ok := e.(domainevent.TestFailed); ok {
			got = append(got, failed.Output)
		}
	}
	if len(got) != 1 || got[0] != "ran\n" {
		t.Errorf("failing test outputs %q, want the coverage run's once", got)
	}
}
