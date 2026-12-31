package check

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The deny side of a map left behind (roborev 1816): after a green test
// edit moved the record and not the map, test_sub weakened in a tree that
// todd has seen, then a production refactor, is denied test-weakened, and
// the last green stays (#1579).
func TestProductionEditAfterTheMapWasLeftBehindJudgesAWeakenedTest(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add + "sub() {\n\techo 1\n}\n", "calc_test.toy": tests})
	c := runner.LoadConfig()
	step := func(file, content, cause string) {
		t.Helper()
		if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, file, content); got.Verdict != "allow" || got.Cause != cause {
			t.Fatalf("%s: got %s %q (reason %q), want allow %q", file, got.Verdict, got.Cause, got.Reason, cause)
		}
		fixture.WriteFile(t, filepath.Join(root, file), content)
	}
	step("calc_test.toy", tests+"test_sub() {\n\t[ \"$(sub 2 2)\" = 0 ]\n}\n", "red")
	step("calc.toy", add+"sub() {\n\techo 0\n}\n", "red")
	step("calc_test.toy", tests+"test_sub() {\n\t[ \"$(sub 3 3)\" = 0 ]\n}\n", "refactor")
	before, _ := base.Load(root)
	m, ok := base.Map(runwire.Kept, toy.Toy{}, runner.WithProject(git.Adapter{}, runner.LoadConfig(), root), root)
	was, _ := before.File(git.Adapter{}, root, "calc_test.toy")
	named, _ := toy.Toy{}.Tests(was)
	if mapped := m.Tree.Tests["calc_test.toy"].Tests["test_sub"]; !ok || mapped == "" || mapped == named["test_sub"] {
		t.Fatalf("the map holds the record's test_sub, want it left behind")
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tests+"test_sub() {\n\t:\n}\n")
	markSeen(t, git.Adapter{}, toy.Toy{}, root)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\nsub() {\n\techo 0\n}\n")

	if got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, before) {
		t.Errorf("the record moved to %+v, want it stayed", now)
	}
}
