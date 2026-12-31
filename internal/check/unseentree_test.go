package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// With a record of a different tree, the first edit makes one start, and the
// edits after it make none: the fix of an own wrong test in the test file is a
// refactor (#1700).
func TestEditOnAnUnseenTreeMakesOneStart(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root, port := vcstest.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests})
	stale, _ := base.Next(toy.Toy{}, base.Record{}, map[string]string{"calc.toy": calc + "\n", "calc_test.toy": tests}, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, stale); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ does, content, cause, start string }{
		{"add a wrong test", tests + "test_own() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n", "red", "green"},
		{"correct it", tests + "test_own() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n", "refactor", ""},
	} {
		got := Check(runwire.Broker, runwire.Kept, port, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", step.content)

		if got.Verdict != "allow" || got.Cause != step.cause || got.Start != step.start {
			t.Errorf("%s: got %s %q with start %q (%s), want allow %q with start %q", step.does, got.Verdict, got.Cause, got.Start, got.Reason, step.cause, step.start)
		}
		if err := os.WriteFile(filepath.Join(root, "calc_test.toy"), []byte(step.content), 0o644); err != nil {
			t.Fatal(err)
		}
		port.OnDisk["calc_test.toy"] = step.content
	}
}
