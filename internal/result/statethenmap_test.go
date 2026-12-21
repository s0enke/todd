package result

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The dirty tests' failures count by the map then leaves (roborev 501):
// then saves HEAD's map, which has sub's test_add failed at T0, so the
// changed test_add in . leaves it out.
func TestStateThenCountsByTheMapThenSaves(t *testing.T) {
	root := preexistingInSub(t)
	head, _ := base.Kept.Head(root)
	if err := base.Kept.SaveHead(root, covermap.Taken{}); err != nil {
		t.Fatal(err)
	}
	c := config()
	c.T0 = true

	s, problem := StateThen(base.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"}, false, func() {
		if err := base.Kept.SaveHead(root, head); err != nil {
			t.Fatal(err)
		}
	})

	if problem != "" || s.Result != lang.Green {
		t.Errorf("got %v %q, units %v; want green: the map then saved has sub's test_add failed at T0", s.Result, problem, s.Units)
	}
}
