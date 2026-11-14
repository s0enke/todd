package check

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/runner"
)

// withRoot gives the exec prefix the project root as an absolute TODD_ROOT
// (#287); a TODD_ROOT the config already has stays (#280).
func TestWithRoot(t *testing.T) {
	abs, _ := filepath.Abs("proj")
	for _, tc := range []struct {
		name      string
		env, want []string
	}{
		{"none yet", []string{"A=1"}, []string{"A=1", "TODD_ROOT=" + abs}},
		{"one there", []string{"TODD_ROOT=/elsewhere"}, []string{"TODD_ROOT=/elsewhere"}},
	} {
		var c runner.Config
		c.Env = tc.env

		if got := withRoot(c, "proj").Env; !slices.Equal(got, tc.want) {
			t.Errorf("%s: env %q, want %q", tc.name, got, tc.want)
		}
	}
}
