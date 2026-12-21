package testedit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Covered names the functions of package pkg that the tests of file the
// edit changed or removed (as before it) run (#81, #298), none if they ran
// only other packages' code (#484), or nil for the whole package: a new
// file, an edit to more than its tests (helpers other tests may use), or no
// tests in it, or a deleted file (#1222).
func Covered(mapsfor base.MapsBuilder, vcs vcs.VCS, l lang.Language, c runner.Config, root, pkg, file, content string) (funcs []string, problem string) {
	old, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) || content == runner.Removed {
		return nil, ""
	}
	if err != nil {
		return nil, "todd could not read " + file + " (" + err.Error() + ")"
	}
	e, err := Changes(l, old, []byte(content))
	if err != nil {
		return nil, "todd could not read " + file + " (" + err.Error() + ")"
	}
	if e.Other {
		return nil, ""
	}
	tests, err := l.Tests(old)
	if err != nil {
		return nil, "todd could not read the tests in " + file + " (" + err.Error() + ")"
	}
	is, _ := l.Tests([]byte(content)) // parses: NonTests did
	var names []string
	for name, src := range tests {
		if is[name] != src {
			names = append(names, name)
		}
	}
	if len(e.Helpers) > 0 || len(e.Decls) > 0 { // the tests a changed helper, type or const reaches (#298)
		cov, problem := testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, nil)
		if problem != "" {
			return nil, problem
		}
		for p, dir := range cov.Packages {
			if dir == filepath.ToSlash(pkg) {
				more, whole := Reached(l, cov.Units, p, root, file, e)
				if whole {
					return nil, ""
				}
				names = append(names, more...)
			}
		}
	}
	sort.Strings(names)
	shadow, problem := runner.ShadowWith(vcs, root, nil, runner.VendorOf(l)...)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	argv, profile := l.Coverage(pkg, names)
	stdout, exit, timedOut, err := c.Run(shadow, c.TestTimeout, argv)
	runner.LogFailures(l, c.Exec, stdout)
	switch {
	case timedOut:
		return nil, "the coverage run took longer than TODD_TEST_TIMEOUT (" + c.TestTimeout.String() + ")"
	case err != nil:
		return nil, "todd could not run the coverage run (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
	case exit != 0:
		return nil, fmt.Sprintf("the coverage run failed (exit %d)", exit)
	}
	b, err := os.ReadFile(filepath.Join(shadow, profile))
	if err != nil {
		return nil, "todd could not read the coverage profile (" + err.Error() + ")"
	}
	funcs, err = l.Covered(shadow, pkg, b)
	if err != nil {
		return nil, "todd could not read the coverage profile (" + err.Error() + ")"
	}
	if len(funcs) == 0 {
		return []string{}, "" // none here: the tests ran only other packages' code (#484)
	}
	return funcs, ""
}
