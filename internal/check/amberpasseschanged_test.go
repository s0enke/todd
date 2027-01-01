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

// A production edit from amber to green with a test file git changed since
// the last green (a merge, #1247) is denied amber-passes, and the deny names
// the file from the record (Q86).
func TestProdEditStepsAmberPassesNamesChangedSinceLastGreen(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	committed := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n"}
	root := fixture.Committed(t, committed)
	r, _ := base.Next(toy.Toy{}, base.Record{}, committed, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), committed["calc_test.toy"]+"test_more() {\n\t[ \"$(add 2 2)\" = 4 ]\n}\n")

	v := prodEditSteps(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom(nil), root, "calc.toy", committed["calc.toy"], judge.State{Result: lang.Amber, Cause: "compile-error"}, judge.State{})

	want := judge.Denied("amber-passes", "this edit takes the tests from amber straight to green, so red was skipped: first fix the build so a test fails on an assertion, then make it pass. Changed since the last green (also by git: merge, checkout): calc_test.toy")
	if !reflect.DeepEqual(v, want) {
		t.Errorf("got %+v, want %+v", v, want)
	}
}
