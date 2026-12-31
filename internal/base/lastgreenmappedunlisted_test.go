package base

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// unlistedOnce is a port whose first list of the changes fails.
type unlistedOnce struct {
	vcs.VCS
	asked *int
}

func (u unlistedOnce) Changed(root, rev string) ([]string, error) {
	if *u.asked++; *u.asked == 1 {
		return nil, errors.New("fatal: a lock")
	}
	return u.VCS.Changed(root, rev)
}

// Without a record, the last green is a commit. A failed list of the changes
// since then would take the tree on disk for the last green's: no map is
// written, and the next call writes the right one (#2161).
func TestLastGreenMappedWithoutTheList(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# a note\n"+add)
	repo.OnDisk["calc.toy"] = "# a note\n" + add
	c := runner.LoadConfig()
	c.Base = "HEAD"
	port := unlistedOnce{repo, new(int)}

	problem := LastGreenMapped(port, toy.Toy{}, c, root)

	if !strings.Contains(problem, "fatal: a lock") || !strings.Contains(problem, "run the same step again") {
		t.Errorf("problem %q, want git's message and the way out", problem)
	}
	if m, ok := covcache.Read[covermap.Cache](root, mapFile); ok {
		t.Errorf("got the map %+v, want none", m)
	}
	if problem := LastGreenMapped(port, toy.Toy{}, c, root); problem != "" {
		t.Fatalf("the second call: problem %q, want none", problem)
	}
	if m, _ := covcache.Read[covermap.Cache](root, mapFile); !m.Tree.Holds("calc.toy", []byte(add)) {
		t.Error("the second call: the map is not of calc.toy at the last green")
	}
}
