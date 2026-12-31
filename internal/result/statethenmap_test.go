package result

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// The dirty tests' failures count by the map then leaves (roborev 501):
// then saves the last green's map, which has sub's test_add failed at T0,
// so the changed test_add in . leaves it out.
func TestStateThenCountsByTheMapThenSaves(t *testing.T) {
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

	if problem != "" || s.Result != lang.Green {
		t.Errorf("got %v %q, units %v; want green: the map then saved has sub's test_add failed at T0", s.Result, problem, s.Units)
	}
}
