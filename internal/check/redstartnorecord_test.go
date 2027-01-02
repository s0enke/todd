package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A record that cannot be saved leaves the red map of its start alone. With no
// record nothing says what changed since the start, so a test-passes deny gets
// the hint of a green base (#1703).
func TestTestPassesWithARedMapAndNoRecordGetsTheHintOfAGreenBase(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	wrong := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 9 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": wrong})
	makeStart(t, git.Adapter{}, toy.Toy{}, root)
	record, err := cachedir.Path(root, "last-green.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(record); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(wrong, "= 9", "= 5", 1))

	defer func() {
		if p := recover(); p != nil {
			t.Errorf("wayOut panics: %v; want the hint that names calc_test.toy", p)
		}
	}()
	got := wayOut(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), judge.Verdict{Verdict: "deny", Cause: "test-passes"}, root)

	if strings.Contains(got.Reason, "red at the start") || !strings.Contains(got.Reason, "calc_test.toy") {
		t.Errorf("got the reason %q, want the hint that names calc_test.toy", got.Reason)
	}
}
