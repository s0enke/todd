package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// fingerprinted is toy with a toolchain fingerprint: its checks use the
// outcome store.
type fingerprinted struct{ toy.Toy }

func (fingerprinted) Fingerprint() []string { return []string{"echo", "toy"} }

// A check emits one domain event with the count of its store lookups and their
// total time (#1591). TestLinesOfACheckShareItsCheckID pins that its line
// joins to the check.
func TestCheckEmitsItsStoreLookups(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	conf := runner.LoadConfig()
	conf.Cache = filepath.Join(t.TempDir(), "outcomes")
	heard := hear(&conf)

	Check(runwire.Broker, runwire.Kept, git.Adapter{}, fingerprinted{}, conf, root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if got := eventsOf[domainevent.StoreLookupsCounted](heard); len(got) != 1 || got[0].Lookups == 0 || got[0].Took <= 0 {
		t.Errorf("got the counts of store lookups %+v, want one with lookups and the time they took", got)
	}
}
