package check

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// forEdit is the config a check judges an edit with: its deadline, an
// outcome store for the project, HEAD as the base, and TODD_ROOT for the
// exec prefix (#615).
func TestForEdit(t *testing.T) {
	var c runner.Config
	c.Deadline = time.Hour

	got := forEdit(c, golang.Go{}, "proj")

	abs, _ := filepath.Abs("proj")
	if got.Base != "HEAD" || !slices.Equal(got.Env, []string{"TODD_ROOT=" + abs}) || got.Outcomes == nil || got.Outcomes.Root != "proj" || time.Until(got.Until) < 59*time.Minute {
		t.Errorf("base %q, env %q, outcomes %+v, until %v; want HEAD, TODD_ROOT, a store of proj, an hour from now", got.Base, got.Env, got.Outcomes, got.Until)
	}
}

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
