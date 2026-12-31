package runwire

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// twoOrders is ordering with two packages of the same hash. The command for
// the order logs its directory.
type twoOrders struct{ ordering }

func (twoOrders) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{".": {"."}, "sub": {"sub"}}, nil
}

func (l twoOrders) ParseImportEdges([]byte) (map[string]string, error) {
	return map[string]string{".": l.hash, "sub": l.hash}, nil
}

// The orders of all packages that one map refresh asks for are built in one
// copy of the tree (#2233): a copy for each package costs time. The copy is
// gone after the refresh.
func TestMapsBuildsEachOrderInOneCopy(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n", "calc_test.toy": ". ./calc.toy\ntest_all() {\n\t:\n}\n"})
	log := filepath.Join(t.TempDir(), "log")
	l := twoOrders{ordering{script: `pwd >> "$0"; echo dep`}}
	l.linking = linking{log: log, list: []string{"true"}}
	for _, hash := range []string{"1", "2"} {
		l.hash = hash
		if a := runner.Maps(runner.Kept, repo, l, runner.LoadConfig()).Map(testrun.MapQ{Root: root}); a.Problem != "" {
			t.Fatalf("problem %q, want none", a.Problem)
		}
	}

	b, _ := os.ReadFile(log)
	lines := strings.Fields(string(b))
	dirs := slices.DeleteFunc(slices.Clone(lines), func(s string) bool { return !filepath.IsAbs(s) })

	if !slices.Contains(lines, "order.") || !slices.Contains(lines, "ordersub") || len(dirs) != 2 || dirs[0] != dirs[1] {
		t.Fatalf("got the log %v, want the orders of . and sub in one directory", lines)
	}
	if _, err := os.Stat(dirs[0]); !os.IsNotExist(err) {
		t.Errorf("the copy %s is still there (%v)", dirs[0], err)
	}
}
