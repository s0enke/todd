package result

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// namesStored is namesSeen with a fingerprint, so a check stores its runs.
type namesStored struct{ namesSeen }

func (namesStored) Fingerprint() []string { return []string{"echo", "names stored"} }

// The dirty run goes through the store (Q88, #595): the next check on the
// same tree runs no dirty test, in State and in AfterGreen.
func TestDirtyRunStored(t *testing.T) {
	for _, tc := range []struct {
		name  string
		after func(lang.Language, runner.Config, string, map[string]string) (judge.State, string)
	}{
		{"State", func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
			return State(runwire.Kept, git.Adapter{}, l, c, root, files, false)
		}},
		{"AfterGreen", func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
			return AfterGreen(runwire.Kept, git.Adapter{}, l, c, root, files)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := toyProject(t)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), toyMore) // a dirty test file
			var names [][]string
			l := namesStored{namesSeen{names: &names}}
			c := config()
			c.Cache = t.TempDir()
			for range 2 {
				c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // a check
				if _, problem := tc.after(l, c, root, map[string]string{"calc.toy": toySwap}); problem != "" {
					t.Fatal(problem)
				}
			}
			if len(names) != 1 {
				t.Errorf("dirty runs %v, want one", names)
			}
		})
	}
}
