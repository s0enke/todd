package check

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// orderNoted is toy that notes the files it is asked for, in order.
type orderNoted struct {
	toy.Toy
	asked *[]string
}

func (o orderNoted) TestFilePackagesCommand(files []string) []string {
	*o.asked = append(*o.asked, files...)
	return nil
}

func (orderNoted) ParseTestFilePackages([]string, []byte) (map[string]string, error) {
	return nil, nil
}

// The language is asked for the changed test files in one order, sorted
// (#1917): they end up in its command.
func TestChangedTestUnitsAskInOrder(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\t:\n}\n"})
	edit := map[string]string{}
	want := []string{"a/a_test.toy", "b/b_test.toy", "c/c_test.toy", "d/d_test.toy", "e/e_test.toy", "f/f_test.toy", "g/g_test.toy", "h/h_test.toy"}
	for _, f := range want {
		edit[f] = "test_new() {\n\t:\n}\n"
	}
	var asked []string

	changedTestUnits(git.Adapter{}, orderNoted{asked: &asked}, runner.Config{TestTimeout: time.Minute}, root, cycle.Rev("HEAD"), edit, lang.CoverageMap{})

	if !slices.Equal(asked, want) {
		t.Errorf("asked for %q, want %q", asked, want)
	}
}
