package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A failing unit of a whole package, one that does not build, names its
// package's tests that passed at the skip base, and no other package's
// (roborev 1567 F1, ADR 0008: broken includes a package that doesn't build).
func TestSkipBaseNamesThePassingTestsOfAFailingPackage(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"sub/sub_test.toy": "test_sub() {\n\t:\n}\n",
	})
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"calc.toy": "add() {\n\tif true\n}\n"}
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", ""}: false}}

	v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, files, after)

	if !ok || v.Cause != "breaks-passing-test" || !strings.HasPrefix(v.Reason, "test_add passed before") {
		t.Errorf("got %+v, %v; want test_add alone broken", v, ok)
	}
}
