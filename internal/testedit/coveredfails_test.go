package testedit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// coverageRun is toy whose coverage run is argv, writing profile, whose
// profile reads as funcs (or err), and whose test names fail to read if
// testsFail.
type coverageRun struct {
	toy.Toy
	argv      []string
	profile   string
	funcs     []string
	err       error
	testsFail bool
}

func (k coverageRun) Coverage(string, []string) ([]string, string) { return k.argv, k.profile }

func (k coverageRun) Covered(string, string, []byte) ([]string, error) { return k.funcs, k.err }

func (k coverageRun) Tests(src []byte) (map[string]string, error) {
	if k.testsFail {
		return nil, errors.New("no tests")
	}
	return k.Toy.Tests(src)
}

const (
	addTest  = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ] || { echo \"want 5\"; return 1; }\n}\n"
	reworded = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ] || { echo \"add 2 3 should be 5\"; return 1; }\n}\n"
)

// Each way Covered can fail is a problem that says which: the old file's
// read, its parse, its tests, the coverage run, its profile. A run whose
// tests ran no code of the package covers no functions there, which is
// not the whole package (nil).
func TestCoveredFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	ok := coverageRun{argv: []string{"sh", "-c", "printf x > cover.out"}, profile: "cover.out", funcs: []string{"Add"}}
	for _, c := range []struct {
		name  string
		old   string // calc_test.toy before the edit; "dir": a directory
		l     coverageRun
		exec  string
		want  string // in the problem
		empty bool   // no problem, no functions, not nil
	}{
		{name: "old file unreadable", old: "dir", l: ok}, // want: the read's own error, with its path
		{name: "old file does not parse", old: "test_add() {\n", l: ok, want: "todd could not read calc_test.toy ("},
		{name: "old tests unreadable", old: addTest, l: coverageRun{argv: ok.argv, profile: ok.profile, testsFail: true}, want: "could not read the tests in calc_test.toy"},
		{name: "run does not start", old: addTest, l: ok, exec: filepath.Join(t.TempDir(), "missing"), want: "check TODD_EXEC"},
		{name: "run fails", old: addTest, l: coverageRun{argv: []string{"sh", "-c", "echo ran; exit 3"}, profile: "cover.out"}, want: "the coverage run failed (exit 3)"},
		{name: "no profile", old: addTest, l: coverageRun{argv: []string{"true"}, profile: "cover.out"}, want: "cover.out"},
		{name: "profile does not read", old: addTest, l: coverageRun{argv: ok.argv, profile: ok.profile, err: errors.New("bad profile")}, want: "bad profile"},
		{name: "ran only other packages", old: addTest, l: coverageRun{argv: ok.argv, profile: ok.profile}, empty: true},
	} {
		root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
		if c.old == "dir" {
			if err := os.Mkdir(filepath.Join(root, "calc_test.toy"), 0o755); err != nil {
				t.Fatal(err)
			}
			c.want = filepath.Join(root, "calc_test.toy")
		} else {
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), c.old)
		}
		cfg := runner.ConfigFrom([]string{"TODD_EXEC=" + c.exec})
		cfg.TestTimeout = 10 * time.Second

		funcs, problem := Covered(runwire.Broker, git.Adapter{}, c.l, cfg, root, ".", "calc_test.toy", reworded)

		if c.empty && (problem != "" || funcs == nil || len(funcs) != 0) || !c.empty && !strings.Contains(problem, c.want) {
			t.Errorf("%s: funcs %#v, problem %q; want %q", c.name, funcs, problem, c.want)
		}
	}
}

// Without a shadow copy, here no temp dir to make it in, the coverage run
// does not run: a problem.
func TestCoveredWithoutShadowCopy(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "cover.out")
	root := fixture.Committed(t, map[string]string{"calc_test.toy": addTest})
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	l := coverageRun{argv: []string{"sh", "-c", `printf x > "$1"`, "sh", profile}, profile: profile, funcs: []string{"Add"}}

	funcs, problem := Covered(runwire.Broker, git.Adapter{}, l, runner.ConfigFrom(nil), root, ".", "calc_test.toy", reworded)

	if !strings.Contains(problem, "could not copy the project") {
		t.Errorf("funcs %v, problem %q; want the copy's problem", funcs, problem)
	}
}
