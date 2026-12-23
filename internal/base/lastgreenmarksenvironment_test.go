package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// The test packages of a last green's map built in another environment than
// the check's are not the check's (#1833): the base's tree is listed, which
// marks none here.
func TestLastGreenTestPackagesInEnvironment(t *testing.T) {
	for name, tc := range map[string]struct {
		built string // the version of the toolchain that built the map
		want  []string
	}{
		"the same": {"1", []string{"helper"}},
		"another":  {"2", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": add, filepath.Join("helper", "h.toy"): helper})
			c := runner.LoadConfig()
			m := covcache.Cache{
				Tree:         covcache.Tree{Environment: runner.MapEnvironment(toolchained{version: tc.built}, c, root)},
				Deps:         map[string][]string{".": {"."}},
				TestPackages: []string{"helper"},
			}
			if err := covcache.Write(root, mapFile, m); err != nil {
				t.Fatal(err)
			}
			l := toolchained{version: "1"}

			got, problem := LastGreenTestPackages(git.Adapter{}, l, l, c, root)

			if !slices.Equal(got, tc.want) || problem != "" {
				t.Errorf("got %q, problem %q; want %q", got, problem, tc.want)
			}
		})
	}
}
