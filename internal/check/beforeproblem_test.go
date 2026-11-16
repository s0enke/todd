package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit whose tree before it cannot be judged is todd's error
// at once: nothing runs after the runs that found the problem. The exec
// prefix logs each run, then fails it.
func TestCheckEditBeforeProblemRunsNothingMore(t *testing.T) {
	add := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      add,
		"calc_test.go": "package calc\n\nimport \"testing\"" + pinsAdd,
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
	_, problem := result.Before(golang.Go{}, c, root)
	before := runs()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	got := checkEdit(golang.Go{}, c, root, "calc.go", add+"\nfunc Sub(a, b int) int { return a - b }\n")

	if want := judge.Denied("todd-error", problem); got != want || problem == "" || runs() != before {
		t.Errorf("got %+v after its runs, want %+v after Before's %d", got, want, before)
	}
}
