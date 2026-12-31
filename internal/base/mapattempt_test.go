package base

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// countedUnmappable is toy whose coverage map run fails and logs that it ran.
type countedUnmappable struct {
	toy.Toy
	log string
}

func (k countedUnmappable) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", "echo run >> " + k.log + "; exit 1"}}
}

// A check tries the map of the last green once: a later reader that asks for
// it gets the first run's problem. The next check tries again (#1422).
func TestLastGreenMappedRunsOncePerCheck(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	l := countedUnmappable{log: filepath.Join(t.TempDir(), "runs.log")}
	for check := 1; check <= 2; check++ {
		c := runner.ForEdit(repo, runner.LoadConfig(), l, root)

		EnsureMap(runwire.Kept, repo, l, c, root)
		problem := LastGreenMapped(runwire.Kept, repo, l, c, root)

		b, _ := os.ReadFile(l.log) // none: no run
		if runs := strings.Count(string(b), "run"); problem == "" || runs != check {
			t.Errorf("check %d: got the problem %q and %d map runs so far, want one for each check and its problem", check, problem, runs)
		}
	}
}
