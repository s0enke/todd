package langtest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// checkRuns checks the fact runs of the row (#2201) in a dir of its own under
// dir. The tree there is the one after the step, with all changes of a bash
// step, also if the step is denied. For none, l does not have the file of the
// step. Else l names a package for the file, and the map run of l gives the
// dir of that package: it is the dir of the fact. The name "" satisfies each
// dir: l has the file and does not know its package.
func (r Row) checkRuns(l lang.Language, dir string, env []string) error {
	if r.Runs == "" {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: runs"+format, append([]any{r.Name}, a...)...)
	}
	changes := slices.Clone(r.Before)
	for ch := &r.Step; ch != nil; ch = ch.More { // a bash step's files, one call (#1545)
		changes = append(changes, *ch)
	}
	dir = filepath.Join(dir, ".todd-runs")
	if err := tree(dir, r.Files, changes); err != nil {
		return fail(": the tree: %v", err)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	stdout, exit, _, err := e.Run(dir, time.Minute, l.DepsCommand())
	if err != nil || exit != 0 {
		return fail(": the listing: exit %d, %v", exit, err)
	}
	file := r.Step.File
	pkgs, err := l.PackagesOf(stdout, []string{file})
	if err != nil {
		return fail(": %v", err)
	}
	pkg, runs := pkgs[file]
	if runs != (r.Runs != "none") {
		return fail(" of %s: %v, want %s", file, runs, r.Runs)
	}
	if pkg == "" { // none, or a name l does not know
		return nil
	}
	m, err := mapRun(l, dir, e, fail)
	if err != nil {
		return err
	}
	if got := m.Packages[pkg]; got != r.Runs {
		return fail(" of %s: %q, its dir %q, want %q", file, pkg, got, r.Runs)
	}
	return nil
}
