package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// For: an edit's check finds its changes since T0 without a record (#560),
// a checkpoint's since its base.
func TestFor(t *testing.T) {
	for _, c := range []struct {
		name string
		t0   bool
		want []string
	}{
		{"an edit's check: since T0", true, nil},
		{"a checkpoint: since HEAD", false, []string{"calc.toy"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add})
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
			repo.OnDisk["calc.toy"] = add + sub
			Of(repo, toy.Toy{}, root)

			if got := For(repo, toy.Toy{}, root, runner.Config{Base: "HEAD", T0: c.t0}).ChangedBy(repo, root); !slices.Equal(got, c.want) {
				t.Errorf("changed %v; want %v", got, c.want)
			}
		})
	}
}
