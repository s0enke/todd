package langtest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// checkPackage checks the row's package fact (#1917) in dir, Check's tree,
// so of an allowed step: the package l names for the step's test file has
// the fact's dir, as l's own coverage map run places its packages. results
// are the units of Check's run: if a package in the fact's dir has one of a
// test of the file, the named package has it. An adapter without the fact
// skips the field.
func (r Row) checkPackage(l lang.Language, dir string, env []string, results map[lang.UnitID]bool) error {
	p, ok := l.(lang.TestFilePackager)
	if !ok || r.Package == "" {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: package"+format, append([]any{r.Name}, a...)...)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	files := []string{r.Step.File}
	var stdout []byte
	if argv := p.TestFilePackagesCommand(files); argv != nil {
		out, exit, _, err := e.Run(dir, time.Minute, argv)
		if err != nil || exit != 0 {
			return fail(": the command: exit %d, %v", exit, err)
		}
		stdout = out
	}
	pkgs, err := p.ParseTestFilePackages(files, stdout)
	if err != nil {
		return fail(": %v", err)
	}
	pkg := pkgs[r.Step.File]
	src, err := os.ReadFile(filepath.Join(dir, r.Step.File))
	if err != nil {
		return fail(": %v", err)
	}
	tests, err := l.Tests(src)
	if err != nil {
		return fail(": the tests: %v", err)
	}
	m, err := mapRun(l, dir, e, fail)
	if err != nil {
		return err
	}
	if got := m.Packages[pkg]; got != r.Package {
		return fail(" of %s: %q, its dir %q, want %q", r.Step.File, pkg, got, r.Package)
	}
	for id := range results {
		_, its := tests[id[1]]
		if _, named := results[lang.UnitID{pkg, id[1]}]; its && !named && m.Packages[id[0]] == r.Package {
			return fail(" of %s: %q, but the run has no result of its %s there", r.Step.File, pkg, id[1])
		}
	}
	return nil
}

// mapRun is l's own coverage map of the tree in dir, with an error of fail.
func mapRun(l lang.Language, dir string, e runner.Exec, fail func(format string, a ...any) error) (lang.CoverageMap, error) {
	units := l.Units(time.Minute, nil)
	var werr error
	for name, content := range units.Files {
		werr = errors.Join(werr, write(filepath.Join(dir, name), string(content)))
	}
	e.Stdin = units.Stdin
	out, _, _, err := e.Run(dir, time.Minute, units.Argv)
	m, parseErr := l.ParseUnits(out)
	if err := errors.Join(werr, err, parseErr); err != nil {
		return lang.CoverageMap{}, fail(": the map: %v", err)
	}
	return m, nil
}
