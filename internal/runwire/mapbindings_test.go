package runwire

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// bindsAndRuns is passesAsked whose command for the bindings is argv, with a
// file of its own.
type bindsAndRuns struct {
	toytest.PassesAsked
	argv []string
}

func (b bindsAndRuns) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Files: map[string][]byte{"own.toy": []byte("own\n")}, Argv: b.argv}
}

func (bindsAndRuns) ParseBindings(stdout []byte) (lang.Bindings, error) {
	return toytest.Bound(string(stdout)), nil
}

// The tree of a map has the bindings of the code that the run read. The file
// of the helper is not in the tree (#2231).
func TestMapOfGivesTheTreeItsBindings(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "old\n"})
	l := bindsAndRuns{toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, []string{"cat", "calc.toy"}}

	a, tree := runner.MapOf(runner.Kept, git.Adapter{}, l, runner.LoadConfig(), testrun.MapQ{Root: root, Files: map[string]string{"calc.toy": "edited\n"}})

	if a.Problem != "" || a.Unbound {
		t.Errorf("got %+v, want a map", a)
	}
	if want := toytest.Bound("edited\n"); !reflect.DeepEqual(tree.Bindings, want) {
		t.Errorf("bindings %v, want %v", tree.Bindings, want)
	}
	if _, ok := tree.Files["own.toy"]; ok {
		t.Errorf("tree %v, want no file of the helper", tree.Files)
	}
}

// If the adapter gives no bindings, the answer is that problem: it has no
// amber cause and no test ran, also of a tree that todd has not seen (#2231).
func TestMapOfATreeWithoutBindingsIsAProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	for name, unseen := range map[string]bool{"seen": false, "unseen": true} {
		log := filepath.Join(t.TempDir(), "log")
		l := bindsAndRuns{toytest.PassesAsked{Log: log}, []string{"false"}}

		a, _ := runner.MapOf(runner.Kept, git.Adapter{}, l, runner.LoadConfig(), testrun.MapQ{Root: root, Unseen: unseen})

		if !strings.Contains(a.Problem, "bindings") || !a.Unbound || a.Cause != "" || a.TimedOut || len(a.Ran) != 0 {
			t.Errorf("%s: got %+v, want only the problem of the bindings", name, a)
		}
		if _, err := os.Stat(log); !os.IsNotExist(err) {
			t.Errorf("%s: a test ran (stat: %v), want none", name, err)
		}
	}
}
