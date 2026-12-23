package outcomes_test

import (
	"testing"

	"github.com/s0enke/todd/internal/outcomes"
)

// A run's environment (#1786) is what the key holds besides the project and
// the command: the fingerprint, the exec prefix and the env. Another project
// or command leaves it; with none of the three there is none.
func TestRunEnvironment(t *testing.T) {
	base := outcomes.Run{Fingerprint: "go1.26.6\n", ExecPrefix: "docker compose run --rm -T go", Env: []string{"A=1"}}
	elsewhere := base
	elsewhere.Root, elsewhere.Tree, elsewhere.Files, elsewhere.Command = "/p", outcomes.Tree{"a.go": "1"}, map[string]string{"b.go": "b"}, goTest
	if got := elsewhere.Environment(); got == "" || got != base.Environment() {
		t.Errorf("another project and command: %q, want %q, not empty", got, base.Environment())
	}
	if got := (outcomes.Run{Root: "/p", Command: goTest}).Environment(); got != "" {
		t.Errorf("no fingerprint, exec prefix or env: %q, want none", got)
	}

	seen := map[string]string{"": "none", base.Environment(): "base"}
	for name, r := range map[string]outcomes.Run{
		"another fingerprint": {Fingerprint: "go1.26.7\n", ExecPrefix: base.ExecPrefix, Env: base.Env},
		"another exec prefix": {Fingerprint: base.Fingerprint, ExecPrefix: "env X=1", Env: base.Env},
		"another env":         {Fingerprint: base.Fingerprint, ExecPrefix: base.ExecPrefix, Env: []string{"A=2"}},
		"a fingerprint only":  {Fingerprint: base.Fingerprint},
		"an exec prefix only": {ExecPrefix: base.ExecPrefix},
		"an env only":         {Env: base.Env},
	} {
		got := r.Environment()
		if same, ok := seen[got]; ok {
			t.Errorf("%s: the environment %q of %s, want its own", name, got, same)
		}
		seen[got] = name
	}
}
