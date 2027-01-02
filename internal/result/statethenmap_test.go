package result

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// The map that then saves takes no failure out of the result: it has sub's
// test_add failed at T0, and the result is red (#1703).
func TestStateThenCountsFailuresOfTheMapThenSaves(t *testing.T) {
	root := preexistingInSub(t)
	last, _ := runwire.Kept.LastGreen(root)
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{}); err != nil {
		t.Fatal(err)
	}
	c := config()
	c.T0 = true

	s, problem := StateThen(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"}, false, func() {
		if err := runwire.Kept.SaveLastGreen(root, last); err != nil {
			t.Fatal(err)
		}
	})

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: sub's test_add fails, also if the map that then saved has it failed", s.Result, problem, s.Units)
	}
}
