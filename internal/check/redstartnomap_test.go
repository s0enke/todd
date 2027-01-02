package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// With no map beside the record, todd does not know that the start was red. A
// test-passes deny then gets the hint of a green base (#1703).
func TestTestPassesWithNoMapOfTheStartGetsTheHintOfAGreenBase(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	right := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": right})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(right, "= 5", "= 9", 1))
	makeStart(t, git.Adapter{}, toy.Toy{}, root)
	runwire.Kept.DropLastGreen(root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), strings.Replace(calc, "$1 + $2", "$2 + $1", 1))
	c := runner.LoadConfig()
	c.T0 = true // an edit's check: HEAD's map does not stand in
	r, saved := base.Load(root)
	if m := base.MapAgainst(runwire.Kept, toy.Toy{}, c, root, r); !saved || m.Held() {
		t.Fatalf("got a record saved %v, a map held %v, want the record of the start and no map", saved, m.Held())
	}

	got := wayOut(runwire.Kept, git.Adapter{}, toy.Toy{}, c, judge.Verdict{Verdict: "deny", Cause: "test-passes"}, root)

	if strings.Contains(got.Reason, "red at the start") || !strings.Contains(got.Reason, "calc_test.toy") {
		t.Errorf("got the reason %q, want the hint that names calc_test.toy", got.Reason)
	}
}
