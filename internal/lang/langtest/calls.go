package langtest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// checkCalls checks the row's calls fact (#2069) in the tree after its step,
// all changes of a bash step and a denied one's too, in a dir of its own under
// dir: for each package dir the fact names, l gives these tests, and for each
// these functions, by file and name. An adapter without the fact skips the
// field.
func (r Row) checkCalls(l lang.Language, dir string, env []string) error {
	c, ok := l.(lang.TestCaller)
	if !ok || r.Calls == nil {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: calls"+format, append([]any{r.Name}, a...)...)
	}
	changes := slices.Clone(r.Before)
	for ch := &r.Step; ch != nil; ch = ch.More { // a bash step's files, one call (#1545)
		changes = append(changes, *ch)
	}
	dir = filepath.Join(dir, ".todd-calls")
	if err := tree(dir, r.Files, changes); err != nil {
		return fail(": the tree: %v", err)
	}
	dirs := slices.Sorted(maps.Keys(r.Calls))
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	stdout, exit, _, err := e.Run(dir, time.Minute, c.TestCallsCommand(dirs))
	if err != nil || exit != 0 {
		return fail(": the command: exit %d, %v", exit, err)
	}
	calls, err := c.ParseTestCalls(dirs, stdout)
	if err != nil {
		return fail(": %v", err)
	}
	for _, pkg := range dirs {
		want := r.Calls[pkg]
		tests, known := calls[pkg]
		if !known {
			return fail(" of %q: unknown, want %v", pkg, want)
		}
		got := map[string][]string{}
		for test, funcs := range tests {
			var names []string
			for f := range funcs {
				names = append(names, f.File+" "+f.Name)
			}
			got[test] = slices.Sorted(slices.Values(names))
		}
		if !maps.EqualFunc(got, want, func(got, want []string) bool {
			return slices.Equal(got, slices.Sorted(slices.Values(want)))
		}) {
			return fail(" of %q: %v, want %v", pkg, got, want)
		}
	}
	return nil
}
