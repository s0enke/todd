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

// checkListing checks the row's reach and built facts (#1409) in the tree
// after its step, a denied one's too, in a dir of its own under dir (Check's
// tree has the allowed changes applied once already), with l's dependency
// listing: reach, for each package dir it names, is the set of dirs
// TestDepDirs gives; built is whether BuiltFiles names the step's file. An
// adapter without the method skips its field.
func (r Row) checkListing(l lang.Language, dir string, env []string) error {
	d, reaches := l.(lang.TestDepDirser)
	b, builds := l.(lang.BuiltFileser)
	reaches = reaches && r.Reach != nil
	builds = builds && r.Built != nil
	if !reaches && !builds {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: "+format, append([]any{r.Name}, a...)...)
	}
	dir = filepath.Join(dir, ".todd-listing")
	if err := tree(dir, r.Files, append(slices.Clone(r.Before), r.Step)); err != nil {
		return fail("the tree: %v", err)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	stdout, exit, _, err := e.Run(dir, time.Minute, l.DepsCommand())
	if err != nil || exit != 0 {
		return fail("the listing: exit %d, %v", exit, err)
	}
	if reaches {
		for pkg, want := range r.Reach {
			got, err := d.TestDepDirs(stdout, pkg)
			if err != nil {
				return fail("reach of %q: %v", pkg, err)
			}
			if got == nil { // unknown, not empty (lang.TestDepDirser)
				return fail("reach of %q: unknown, want %v", pkg, want)
			}
			if dirs, want := slices.Sorted(maps.Keys(got)), slices.Sorted(slices.Values(want)); !slices.Equal(dirs, want) {
				return fail("reach of %q: %v, want %v", pkg, dirs, want)
			}
		}
	}
	if builds {
		built, err := b.BuiltFiles(stdout)
		if err != nil {
			return fail("built: %v", err)
		}
		if built[r.Step.File] != *r.Built {
			return fail("built: %v, want %v", built[r.Step.File], *r.Built)
		}
	}
	return nil
}
