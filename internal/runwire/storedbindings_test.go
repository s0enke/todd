package runwire

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// countsLoads is passesAsked whose command for the bindings adds a line to
// the file loads.
type countsLoads struct {
	toytest.PassesAsked
	loads string
}

func (l countsLoads) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo load >> "$0"; cat calc.toy`, l.loads}}
}

func (countsLoads) ParseBindings(stdout []byte) (lang.Bindings, error) {
	return toytest.Bound(string(stdout)), nil
}

// The bindings of the project with an edit come from the kept map of the
// same tree too, without a load (#2234). Another edit is loaded.
func TestBindingsTakesThoseOfTheKeptMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "old\n"})
	l := countsLoads{toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, filepath.Join(t.TempDir(), "loads")}
	edit := map[string]string{"calc.toy": "edited\n"}
	c := runner.LoadConfig()
	c.Env = []string{"A=1"} // so that the environment is not empty
	if a, _ := runner.MapOf(runner.Kept, git.Adapter{}, l, c, testrun.MapQ{Root: root, Files: edit}); a.Problem != "" {
		t.Fatal(a.Problem)
	}
	for _, tc := range []struct {
		calc  string
		loads int // with the one of the map
	}{{"edited\n", 1}, {"another\n", 2}} {
		got, err := runner.Bindings(runner.Kept, git.Adapter{}, l, c, root, map[string]string{"calc.toy": tc.calc})

		if err != nil || !reflect.DeepEqual(got, toytest.Bound(tc.calc)) {
			t.Errorf("%q: got %v, error %v; want %v", tc.calc, got, err, toytest.Bound(tc.calc))
		}
		b, _ := os.ReadFile(l.loads)
		if n := strings.Count(string(b), "load"); n != tc.loads {
			t.Errorf("%q: %d loads, want %d", tc.calc, n, tc.loads)
		}
	}
}

// A tree whose kept map has its bindings causes no load, also in a later
// check, and the tree of the answer has them (#2234). Another tree is loaded.
func TestMapOfTakesTheBindingsOfTheKeptMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "old\n"})
	l := countsLoads{toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, filepath.Join(t.TempDir(), "loads")}
	for _, tc := range []struct {
		name, calc string
		loads      int // of all checks until then
	}{
		{"a new tree", "old\n", 1},
		{"the same tree", "old\n", 1},
		{"another tree", "edited\n", 2},
		{"the first tree again", "old\n", 2},
	} {
		a, tree := runner.MapOf(runner.Kept, git.Adapter{}, l, runner.LoadConfig(), testrun.MapQ{Root: root, Files: map[string]string{"calc.toy": tc.calc}})

		if a.Problem != "" || !reflect.DeepEqual(tree.Bindings, toytest.Bound(tc.calc)) {
			t.Errorf("%s: problem %q, bindings %v; want %v", tc.name, a.Problem, tree.Bindings, toytest.Bound(tc.calc))
		}
		b, _ := os.ReadFile(l.loads)
		if n := strings.Count(string(b), "load"); n != tc.loads {
			t.Errorf("%s: %d loads, want %d", tc.name, n, tc.loads)
		}
	}
}

// A scanned tree that todd cannot copy, and that no kept map is of, has no
// answer for its bindings (Q168), and the command does not run.
func TestBindingsOfWithoutACopyOfTheTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	l := countsLoads{loads: filepath.Join(t.TempDir(), "loads")}

	got, err := runner.BindingsOf(runner.Kept, git.Adapter{}, l, runner.LoadConfig(), t.TempDir(), filepath.Join(t.TempDir(), "none"), covermap.Tree{})

	if got != nil || err == nil {
		t.Errorf("got %v (%v), want only an error", got, err)
	}
	if b, err := os.ReadFile(l.loads); err == nil {
		t.Errorf("the command ran: %q", b)
	}
}
