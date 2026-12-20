package cycle

import (
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// diffTool is an adapter whose diff-mode mutation run is argv.
type diffTool struct {
	lang.Language
	argv []string
}

func (d diffTool) DiffMutation(string) ([]string, string) { return d.argv, "report.json" }

// TestsDiffMutation is DiffMutation: the double runs no tests (#496).
func (d diffTool) TestsDiffMutation(dir string, _ []string, _ time.Duration) ([]string, string) {
	return d.DiffMutation(dir)
}

// In diff mode the mutation tool runs in a git repo whose HEAD holds the
// HEAD versions of the cycle's changed files, with the new files added, so
// `git diff HEAD` is the cycle's change (#361, ADR 0010). The repo is gone
// when the run ends, and the run keeps the tool's exit code.
func TestDiffingRunsTheToolAgainstHead(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n", "calc/sub.go": "package calc\n"})
	tool := diffTool{argv: []string{"sh", "-c", "git diff --name-only HEAD > seen; exit 3"}}

	l, files := Diffing(tool, root, Rev("HEAD"), map[string]string{
		"calc/calc.go": "package calc\n\nvar x = 1\n",
		"calc/mul.go":  "package calc\n",
		"calc/div.go":  "package calc\n",
	})

	shadow := t.TempDir() // as todd's shadow copy: the project without .git, files set
	for name, content := range map[string]string{"go.mod": "module calc\n", "calc/sub.go": "package calc\n"} {
		write(t, filepath.Join(shadow, name), content)
	}
	for name, content := range files {
		write(t, filepath.Join(shadow, name), content)
	}
	argv, _ := l.Mutation("calc", nil)
	run := exec.Command(argv[0], argv[1:]...)
	run.Dir = shadow
	err := run.Run()

	if exit := new(exec.ExitError); !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Errorf("run: got %v, want exit 3", err)
	}
	if seen, _ := os.ReadFile(filepath.Join(shadow, "seen")); string(seen) != "calc/calc.go\ncalc/div.go\ncalc/mul.go\n" {
		t.Errorf("git diff saw %q, want the changed and the new files", seen)
	}
	for _, left := range []string{".git", ".todd-base", ".todd-new"} {
		if _, err := os.Stat(filepath.Join(shadow, left)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s left in the shadow copy (%v)", left, err)
		}
	}
}

// An adapter without a diff mode keeps its mutation run and the files.
func TestDiffingLeavesOtherAdaptersAlone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"})
	files := map[string]string{"calc/calc.go": "package calc\n\nvar x = 1\n"}
	var plain lang.Language

	l, got := Diffing(plain, root, Rev("HEAD"), files)

	if l != plain || !maps.Equal(got, files) {
		t.Errorf("got %v, %q; want the adapter and files unchanged", l, got)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
