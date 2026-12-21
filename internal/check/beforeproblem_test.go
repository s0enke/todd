package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit whose tree before it cannot be judged is todd's error
// at once: nothing runs after the runs that found the problem. The exec
// prefix logs each run, then fails it.
func TestCheckEditBeforeProblemRunsNothingMore(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      add,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	log := filepath.Join(t.TempDir(), "runs")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\necho >> "+log+"\nexit 3\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix})
	runs := func() int {
		b, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return strings.Count(string(b), "\n")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	_, problem := result.BeforeOf(result.Kept, git.Adapter{}, toy.Toy{}, c, root, nil)
	before := runs()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	got := checkEdit(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", add+"sub() {\n\techo $(($1 - $2))\n}\n")

	if want := judge.Denied("todd-error", problem); got != want || problem == "" || runs() != before {
		t.Errorf("got %+v after its runs, want %+v after Before's %d", got, want, before)
	}
}
