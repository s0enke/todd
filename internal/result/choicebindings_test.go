package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// readsBindings is pinned whose function add uses the package that the last
// line of calc.toy names.
type readsBindings struct{ pinned }

func (readsBindings) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"tail", "-n", "1", "calc.toy"}}
}

func (readsBindings) ParseBindings(stdout []byte) (lang.Bindings, error) {
	return lang.Bindings{"calc.toy": {"add": {{Name: "x.F", Path: string(stdout)}}}}, nil
}

// An edit after which a function uses another package affects the tests that
// ran the function, and no other test, also if no line of code changes. An
// edit after which it uses the same package affects none (#2232).
func TestChooseSeesTheBindingsOfTheEdit(t *testing.T) {
	for _, c := range []struct {
		name, edit string
		want       []string
	}{
		{"another package", toyCalc + "# bad\n", []string{"ran_0"}},
		{"the same package", toyCalc + "# a comment\n# good\n", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			root, log := toyProject(t)
			l := readsBindings{pinned{toolchain: "ours", log: log}}
			green := built{name: "green", calc: toyCalc + "# good\n", toolchain: "ours", ran: 1, idle: 1}.in(t, root)
			green.Tree.Bindings, _ = l.ParseBindings([]byte("# good\n"))
			if err := runwire.Kept.SaveHead(root, green); err != nil {
				t.Fatal(err)
			}

			ch, problem := choose(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": c.edit})
			defer func() { _ = os.RemoveAll(ch.dir) }()

			if problem != "" || ch.units == nil {
				t.Fatalf("units %v, problem %q; want the affected units", ch.units, problem)
			}
			var tests []string
			for _, u := range ch.units {
				tests = append(tests, u.Test)
			}
			if !slices.Equal(tests, c.want) {
				t.Errorf("units %q, want %q", tests, c.want)
			}
		})
	}
}
