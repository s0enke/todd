package contract

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/start"
)

// builds is a module whose one tested package builds and passes.
var builds = map[string]string{
	"go.mod":            "module example.com/m\n\ngo 1.24\n",
	"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
	"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
}

// unseenRun runs argv in dir with the project's go. GOFLAGS is cleared, as
// for the contract rows (#166).
func unseenRun(t *testing.T, dir string, argv []string) []byte {
	t.Helper()
	return analysisRun(t, dir, &lang.Analysis{Argv: argv})
}

// analysisRun is unseenRun for the command of a, with its stdin.
func analysisRun(t *testing.T, dir string, a *lang.Analysis) []byte {
	t.Helper()
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}, Stdin: a.Stdin}
	out, _, timedOut, err := e.Run(dir, 5*time.Minute, a.Argv)
	if err != nil || timedOut {
		t.Fatalf("%v: timed out %v (%v)\n%s", a.Argv, timedOut, err, out)
	}
	return out
}

// unseenIn writes the module builds with files into a new dir, and gives the
// dir and what the units run of no unit tells of it as an unseen tree.
func unseenIn(t *testing.T, files map[string]string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	a := golang.Go{}.UnitsOfUnseen(time.Minute, []lang.Unit{})
	all := maps.Clone(builds)
	maps.Copy(all, files)
	for name, content := range a.Files {
		all[name] = string(content)
	}
	for name, content := range all {
		write(t, filepath.Join(dir, name), content)
	}
	_, err := golang.Go{}.ParseUnits(analysisRun(t, dir, a))
	return dir, err
}

// Of an unseen tree the units run tells that a package does not build, and
// which, also if no asked test needs it (#2059).
func TestUnseenTreeThatDoesNotBuild(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		files map[string]string
		names []string // what the error may name, as go names a failed build: for a missing module the import
	}{
		"a type error in a package without tests": {map[string]string{"tool/tool.go": "package tool\n\nvar X int = \"x\"\n"}, []string{"example.com/m/tool"}},
		"a new file of a tested package":          {map[string]string{"calc/more.go": "package calc\n\nfunc Add() {}\n"}, []string{"example.com/m/calc", "example.com/m/calc [example.com/m/calc.test]"}},
		"a syntax error in a production file":     {map[string]string{"tool/tool.go": "package tool\n\nfunc {\n"}, []string{"example.com/m/tool"}},
		"a syntax error in a test file":           {map[string]string{"tool/tool_test.go": "package tool\n\nfunc {\n"}, []string{"example.com/m/tool.test"}},
		"an import cycle": {map[string]string{
			"a/a.go": "package a\n\nimport _ \"example.com/m/b\"\n",
			"b/b.go": "package b\n\nimport _ \"example.com/m/a\"\n",
		}, []string{"example.com/m/a", "example.com/m/b"}},
		"a missing module": {map[string]string{"tool/tool.go": "package tool\n\nimport _ \"example.org/none\"\n"}, []string{"example.org/none"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := unseenIn(t, c.files)

			if !errors.Is(err, lang.ErrNoBuild) || !slices.Contains(c.names, strings.TrimPrefix(err.Error(), "go file does not build: ")) {
				t.Errorf("got %v, want that one of %q does not build", err, c.names)
			}
		})
	}
}

// A file behind a build tag that is off is no part of the build.
func TestUnseenTreeWithABrokenFileBehindATagBuilds(t *testing.T) {
	t.Parallel()

	_, err := unseenIn(t, map[string]string{"tool/doc.go": "package tool\n", "tool/off.go": "//go:build off\n\npackage tool\n\nvar X int = \"x\"\n"})

	if err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

// A module without a package has nothing that does not build: its map is
// empty, as that of Units is.
func TestUnseenTreeWithoutAPackageBuilds(t *testing.T) {
	t.Parallel()
	for name, files := range map[string]map[string]string{
		"only a go.mod":               {"go.mod": builds["go.mod"]},
		"each file behind an off tag": {"go.mod": builds["go.mod"], "tool/off.go": "//go:build off\n\npackage tool\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for way, a := range map[string]*lang.Analysis{
				"Units":         golang.Go{}.Units(time.Minute, []lang.Unit{}),
				"UnitsOfUnseen": golang.Go{}.UnitsOfUnseen(time.Minute, []lang.Unit{}),
			} {
				dir := t.TempDir()
				for name, content := range files {
					write(t, filepath.Join(dir, name), content)
				}
				for name, content := range a.Files {
					write(t, filepath.Join(dir, name), string(content))
				}

				m, err := golang.Go{}.ParseUnits(analysisRun(t, dir, a))

				if err != nil || len(m.Units) != 0 || len(m.Packages) != 0 {
					t.Errorf("%s: units %v, packages %v (%v); want an empty map", way, m.Units, m.Packages, err)
				}
			}
		})
	}
}

// For a vet finding the units run of an unseen tree tells what the plain run
// of the same tree does: a start and a check agree on it.
func TestUnseenTreeWithAVetFindingIsAsThePlainRun(t *testing.T) {
	t.Parallel()

	dir, err := unseenIn(t, map[string]string{
		"tool/tool.go":      "package tool\n\nimport \"fmt\"\n\nfunc Say() { fmt.Printf(\"%d\\n\", \"x\") }\n",
		"tool/tool_test.go": "package tool\n\nimport \"testing\"\n\nfunc TestSay(t *testing.T) { Say() }\n",
	})
	_, cause := golang.Go{}.Parse(unseenRun(t, dir, golang.Go{}.TestCommand(time.Minute)))

	if cause != "compile-error" || !errors.Is(err, lang.ErrNoBuild) {
		t.Errorf("plain run: cause %q, unseen tree: %v; want both to say that it does not build", cause, err)
	}
}

// The way from a start to the go tool: a package that no test uses and that
// does not build, as a pull may bring it, makes the start amber; after its
// repair the next start is green (#2059).
func TestStartOfAPulledPackageThatDoesNotBuild(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := fixture.Committed(t, builds)
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
	for _, step := range []struct {
		name, tool string
		result     lang.Result
		cause      string
	}{
		{"the pull", "package main\n\nfunc main() { none() }\n", lang.Amber, "compile-error"},
		{"the repair", "package main\n\nfunc main() {}\n", lang.Green, ""},
	} {
		fixture.WriteFile(t, filepath.Join(root, "cmd/tool/main.go"), step.tool)

		s, started, problem := start.Before(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, root)

		if !started || problem != "" || s.Result != step.result || s.Cause != step.cause {
			t.Errorf("%s: got %v %q, started %v, problem %q; want a start: %v %q", step.name, s.Result, s.Cause, started, problem, step.result, step.cause)
		}
	}
}
