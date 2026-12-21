package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// unbuiltTestPackaged is testPackaged whose listing says no test build
// compiles any test file.
type unbuiltTestPackaged struct{ testPackaged }

func (unbuiltTestPackaged) BuiltTestFiles([]byte) (map[string]bool, error) {
	return map[string]bool{}, nil
}

func (k unbuiltTestPackaged) WithTestPackages(dirs []string) lang.Language {
	k.testPackaged = k.testPackaged.WithTestPackages(dirs).(testPackaged)
	return k
}

// A testing helper's code (#629) is no test file a test build compiles:
// other dirs import it, so an edit to it keeps the judged path (#1410).
func TestEditToTestPackageIsBuilt(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	seed := "seed() {\n\techo 1\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"fixture/fixture.toy": seed,
	})
	if err := Kept.SaveHead(root, covermap.Cache{TestPackages: []string{"fixture"}}); err != nil {
		t.Fatal(err)
	}
	l := unbuiltTestPackaged{testPackaged{listed: "fixture", log: filepath.Join(t.TempDir(), "runs")}}

	v := checkEdit(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, l, runner.ForEdit(runner.LoadConfig(), l, root), root, "fixture/fixture.toy", seed+"three() {\n\techo 3\n}\n")

	if v.Verdict != "allow" || v.Cause != "refactor" {
		t.Errorf("got %+v, want allow refactor", v)
	}
}
