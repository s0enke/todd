package refactor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The result before a test edit is that of the package's tests and the
// dirty ones, by name, and green without a run if there are none. With dirty
// production code it is that of result.Of: here, without a coverage map, that
// of every test. A test file that todd cannot read, or a run that fails, is a
// problem.
func TestBeforeResult(t *testing.T) {
	for _, c := range []struct {
		name    string
		pkg     string            // "" for "."
		files   map[string]string // the project, besides calc.toy and calc_test.toy
		dirty   map[string]string // uncommitted
		link    string            // a test file that links nowhere
		k       toyScripted
		hang    bool // the check's deadline is near
		result  lang.Result
		cause   string
		problem bool
		runs    []string // these runs, unless nil
	}{
		{name: "red", k: toyScripted{named: toyRed}, result: lang.Red, runs: []string{"named+test_add+test_sub"}},
		{name: "amber", k: toyScripted{named: toyBuilt}, result: lang.Amber, cause: "compile-error", runs: []string{"named+test_add+test_sub"}},
		{name: "the tests fail to run", k: toyScripted{namedFails: true}, problem: true, runs: []string{"named+test_add+test_sub"}},
		{name: "a dirty test elsewhere runs too", dirty: map[string]string{"lib/lib_test.toy": "test_lib() {\n\t:\n}\n"},
			k: toyScripted{named: toyGreen}, result: lang.Green, runs: []string{"named+test_add+test_lib+test_sub"}},
		{name: "a package without tests runs nothing", pkg: "lib", files: map[string]string{"lib/lib.toy": ": lib\n"}, result: lang.Green, runs: []string{}},
		{name: "a test file that cannot be read", link: "broken_test.toy", problem: true, runs: []string{}},
		{name: "a test file that does not parse", files: map[string]string{"bad_test.toy": "test_bad() {\n"}, problem: true, runs: []string{}},
		{name: "the tests time out", k: toyScripted{namedHangs: true}, hang: true, result: lang.Amber, cause: "timeout"},
		{name: "a dirty production file runs every test", dirty: map[string]string{"calc.toy": toyCalc + "# soon\n"},
			k: toyScripted{named: toyGreen, all: toyRed}, result: lang.Red, runs: []string{"named+", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
			files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
			for f, src := range c.files {
				files[f] = src
			}
			root := fixture.Committed(t, files)
			base.Of(git.Adapter{}, c.k, root) // todd's first check saw the commit: T0 (#560)
			for f, src := range c.dirty {
				fixture.WriteFile(t, filepath.Join(root, f), src)
			}
			if c.link != "" {
				if err := os.Symlink("nowhere", filepath.Join(root, c.link)); err != nil {
					t.Fatal(err)
				}
			}
			k := c.k
			k.log = filepath.Join(t.TempDir(), "runs")
			cfg := runner.LoadConfig()
			cfg.TestTimeout = 10 * time.Second
			cfg.Base = "HEAD"
			if c.hang {
				cfg.Until = time.Now().Add(time.Second)
			}

			got, cause, problem := before.BeforeResult(runwire.Kept, git.Adapter{}, k, cfg, root, filepath.Join(".", c.pkg))

			ran := runs(t, k.log)
			if (problem != "") != c.problem || !c.problem && (got != c.result || cause != c.cause) || c.runs != nil && !slices.Equal(ran, c.runs) {
				t.Errorf("got %v %q (problem %q), runs %v; want %v %q (a problem: %v), runs %v", got, cause, problem, ran, c.result, c.cause, c.problem, c.runs)
			}
		})
	}
}
