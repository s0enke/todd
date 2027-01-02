package check

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// Without an upstream, a check emits no upstream move (#1254).
func TestCheckTestEmitsNoUpstreamMove(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": green}
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	conf := runner.LoadConfig()
	heard := hear(&conf)

	checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", green+"test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n")

	if moved := eventsOf[domainevent.LastGreenUpstreamMoved](heard); len(moved) != 0 || toolsRan(heard) == 0 {
		t.Errorf("got the upstream moves %+v and %d tool runs, want no move, and the runs of the check", moved, toolsRan(heard))
	}
}
