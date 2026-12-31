package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// loggedPrint is toy with a toolchain fingerprint that adds a line to log
// each time it runs.
type loggedPrint struct {
	toy.Toy
	log string
}

func (l loggedPrint) Fingerprint() []string {
	return []string{"sh", "-c", `echo run >> "$0"; echo toolchain`, l.log}
}

// A checkpoint runs the toolchain fingerprint of its tree once, however many
// of its readers compare the environment of a map (#1833).
func TestCheckTreeRunsTheFingerprintOnce(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": test,
	})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(test, "= 5 ]", "-eq 5 ]", 1))
	l := loggedPrint{log: filepath.Join(t.TempDir(), "log")}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{}); err != nil { // with a HEAD map, todd builds none in a copy of HEAD
		t.Fatal(err)
	}

	got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD")

	runs, _ := os.ReadFile(l.log)
	if n := strings.Count(string(runs), "run"); n != 1 || got.Cause != "refactor" {
		t.Errorf("%d fingerprint runs, verdict %+v; want one run and a refactor", n, got)
	}
}
