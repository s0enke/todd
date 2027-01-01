package check

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit's amber-passes deny names the files upstream delivered
// when its base under the last green moved (a pull, #1254).
func TestProdEditStepsAmberPassesNamesUpstreamMoved(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	committed := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n"}
	origin := fixture.Committed(t, committed)
	root := filepath.Join(t.TempDir(), "clone")
	fixture.Git(t, origin, "clone", "-q", origin, root)
	r, _ := base.Next(toy.Toy{}, base.Record{}, committed, base.Step{Allowed: true, Green: true, Judged: true})
	r.Base = fixture.Git(t, root, "rev-parse", "HEAD")
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(origin, "calc_test.toy"), committed["calc_test.toy"]+"test_more() {\n\t[ \"$(add 2 2)\" = 4 ]\n}\n")
	fixture.Git(t, origin, "commit", "-q", "-am", "upstream")
	fixture.Git(t, root, "pull", "-q", "--ff-only")

	v := prodEditSteps(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom(nil), root, "calc.toy", committed["calc.toy"], judge.State{Result: lang.Amber, Cause: "compile-error"}, judge.State{})

	want := judge.Denied("amber-passes", "this edit takes the tests from amber straight to green, so red was skipped: first fix the build so a test fails on an assertion, then make it pass. Changed since the last green (also by git: merge, checkout): calc_test.toy; delivered by upstream: calc_test.toy")
	if !reflect.DeepEqual(v, want) {
		t.Errorf("got %+v, want %+v", v, want)
	}
}
