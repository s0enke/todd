package check

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit after a green test edit left the map behind moves the
// record, and the map beside it is of the record's tree: it holds calc.toy
// as the edit wrote it (#1579, tech lead's review of #1588). The last
// green's map, built to judge the changed tests, is not.
func TestProductionEditAfterTheMapWasLeftBehindRecordsTheMapOfItsTree(t *testing.T) {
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
	step("calc_test.toy", tests+"test_sub() {\n\t[ \"$(sub 3 3)\" = 0 ]\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "red")
	edit := add + "sub() {\n\techo $(($1 - $2))\n}\n"

	step("calc.toy", edit, "red")

	sum := sha256.Sum256([]byte(edit))
	want := hex.EncodeToString(sum[:])
	if m, _ := base.Map(runwire.Kept, toy.Toy{}, runner.WithProject(git.Adapter{}, runner.LoadConfig(), root), root); m.Tree.Files["calc.toy"] != want {
		t.Errorf("the record's map holds calc.toy %s; want the edit's %s", m.Tree.Files["calc.toy"], want)
	}
}
