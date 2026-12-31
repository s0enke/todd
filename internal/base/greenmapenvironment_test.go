package base

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A map built in another environment than the check's is not held against
// the last green, and nothing moves through a removal (#1833).
func TestMapAgainstInEnvironment(t *testing.T) {
	for name, tc := range map[string]struct {
		built   string // the version of the toolchain that built the map
		held    bool
		problem string
	}{
		"the same": {"1", true, ""},
		"another":  {"2", false, "todd has no map of the last green that it can move through this removal"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := t.TempDir()
			c := runner.LoadConfig()
			m := covermap.Taken{Tree: covermap.Tree{Environment: runner.MapEnvironment(toolchained{version: tc.built}, c, root)}}
			if err := runwire.Kept.SaveLastGreen(root, m); err != nil {
				t.Fatal(err)
			}

			g := MapAgainst(runwire.Kept, toolchained{Toy: toy.Toy{}, version: "1"}, c, root, Record{})

			if _, problem := g.Moved(vcstest.Memory{T: t, Top: root, NoRepo: true}); g.Held() != tc.held || problem != tc.problem {
				t.Errorf("held %v, problem %q; want %v, %q", g.Held(), problem, tc.held, tc.problem)
			}
		})
	}
}
