package result

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// bindsHelper is toy whose helper two uses the package that the last line of
// helpers_test.toy names. A last line "# none" gives no answer.
type bindsHelper struct{ toy.Toy }

func (bindsHelper) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `tail -n 1 helpers_test.toy | grep -v none`}}
}

func (bindsHelper) ParseBindings(stdout []byte) (lang.Bindings, error) {
	return lang.Bindings{"helpers_test.toy": {"two": {{Name: "x.F", Path: string(stdout)}}}}, nil
}

// A test edit after which a helper uses another package runs the package
// whole, also if no line of code changes. One after which it uses the same
// package runs only the dirty test. Without the bindings of the edit todd
// cannot say which it is: that is a problem (#2232).
func TestStateSeesTheBindingsOfAHelper(t *testing.T) {
	two, four := lang.UnitID{".", "test_two"}, lang.UnitID{".", "test_four"}
	for _, tc := range []struct {
		name, edit, problem string
		units               map[lang.UnitID]bool
	}{
		{"another package", helpersFile + "# bad\n", "", map[lang.UnitID]bool{two: true, four: true}},
		{"the same package", helpersFile + "# a comment\n# good\n", "", map[lang.UnitID]bool{two: true}},
		{"no answer", helpersFile + "# none\n", "todd could not read the bindings of the code (", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CACHE_HOME", home)
			l := bindsHelper{}
			files := map[string]string{"helpers_test.toy": helpersFile + "# good\n", "other_test.toy": otherFile}
			root := fixture.Committed(t, files)
			tree := t.TempDir() // HEAD's files, as a shadow copy has them: no .git
			for f, content := range files {
				fixture.WriteFile(t, filepath.Join(tree, f), content)
			}
			head, err := staleness.Scan(git.Adapter{}, tree, l)
			if err != nil {
				t.Fatal(err)
			}
			head.Bindings, _ = l.ParseBindings([]byte("# good\n"))
			if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
				Units:    []lang.Unit{{Package: ".", Test: "test_two"}, {Package: ".", Test: "test_four"}},
				Packages: map[string]string{".": "."},
			}}); err != nil {
				t.Fatal(err)
			}

			s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"helpers_test.toy": tc.edit}, false)

			if !strings.HasPrefix(problem, tc.problem) || (problem == "") != (tc.problem == "") {
				t.Errorf("problem %q, want %q", problem, tc.problem)
			}
			if tc.units != nil && !maps.Equal(s.Units, tc.units) {
				t.Errorf("units %v, want %v", s.Units, tc.units)
			}
		})
	}
}
