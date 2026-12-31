package result

import (
	"os"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// unanswered is pinned whose command for the bindings fails.
type unanswered struct{ pinned }

func (unanswered) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"false"}}
}

func (unanswered) ParseBindings([]byte) (lang.Bindings, error) { return lang.Bindings{}, nil }

const unbound = "todd could not read the bindings of the code ("

// Without the bindings of the edit todd cannot say which tests it affects.
// That is a problem, and no reason to run every test instead (#2232, Q168).
func TestChooseWithoutTheBindingsOfTheEdit(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	if err := runwire.Kept.SaveHead(root, built{name: "green", calc: toyCalc, toolchain: "ours", ran: 1}.in(t, root)); err != nil {
		t.Fatal(err)
	}

	ch, problem := choose(runwire.Kept, git.Adapter{}, unanswered{pinned{toolchain: "ours", log: log}}, config(), root, map[string]string{"calc.toy": toySwap})
	defer func() { _ = os.RemoveAll(ch.dir) }()

	if !strings.HasPrefix(problem, unbound) || ch.dir != "" {
		t.Errorf("problem %q with the copy %q, want %q and no copy", problem, ch.dir, unbound)
	}
}

// A test edit that leaves no dirty test, here one of a helper alone, has the
// same problem (#2232).
func TestStateOfAHelperWithoutItsBindings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	const helper = "two() {\n\techo 2\n}\n"
	root := fixture.Committed(t, map[string]string{"helpers_test.toy": helper, "other_test.toy": otherFile})
	dir, problem := runner.ShadowWith(git.Adapter{}, root, nil)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	l := unanswered{pinned{toolchain: "ours", log: os.DevNull}}
	tree, err := staleness.Scan(git.Adapter{}, dir, l)
	if err != nil {
		t.Fatal(err)
	}
	tree.Environment = runner.MapEnvironment(l, config(), root)
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: tree, Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_four"}}, Packages: map[string]string{".": "."}}}); err != nil {
		t.Fatal(err)
	}

	s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"helpers_test.toy": helper + "# more\n"}, false)

	if !strings.HasPrefix(problem, unbound) {
		t.Errorf("got %v %v, problem %q; want the problem %q", s.Result, s.Units, problem, unbound)
	}
}
