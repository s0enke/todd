package check

import (
	"fmt"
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

// The deny for tests broken since the skip base names the first
// judge.MaxListed of them and how many more, at both places (#1641).
func TestBrokenSinceSkipBaseLimitsNames(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := ". ./calc.toy\n"
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{}}
	var listed []string
	for i := range judge.MaxListed + 2 {
		name := fmt.Sprintf("test_%02d", i)
		tests += name + "() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
		after.Units[lang.UnitID{".", name}] = false
		if i < judge.MaxListed {
			listed = append(listed, name)
		}
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": tests,
	})
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}

	v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, after)

	names := strings.Join(listed, ", ") + " and 2 more"
	want := names + " passed before the edits to calc.toy: if intended, change " + names + " first so it expects the new behaviour"
	if !ok || v.Cause != "breaks-passing-test" || v.Reason != want {
		t.Errorf("got %+v, %v; want breaks-passing-test: %s", v, ok, want)
	}
}
