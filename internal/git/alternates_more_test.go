package git

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Two shows of one repo where the later one ends first (roborev 2773): its
// done takes its own objects, and the earlier show's stay.
func TestShownObjectsLastUntilTheirOwnDoneInEitherOrder(t *testing.T) {
	a := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	first, second := t.TempDir(), t.TempDir()
	alternates := func() string {
		for _, e := range command(a, "status").Env {
			if v, ok := strings.CutPrefix(e, "GIT_ALTERNATE_OBJECT_DIRECTORIES="); ok {
				return v
			}
		}
		return ""
	}

	doneFirst := showObjects(a, first)
	doneSecond := showObjects(a, second)
	doneSecond()
	afterSecond := alternates()
	doneFirst()

	if afterSecond != first {
		t.Errorf("alternates after the second done %q, want the first's %q", afterSecond, first)
	}
}

// A command in a shown repo keeps its args and the process's env beside the
// alternates (roborev 2773).
func TestCommandOfAShownRepoKeepsArgsAndEnv(t *testing.T) {
	a := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	t.Setenv("TODD_TEST_KEPT", "yes")
	done := showObjects(a, t.TempDir())
	defer done()

	cmd := command(a, "status", "--short")

	if !slices.Equal(cmd.Args, []string{"git", "status", "--short"}) {
		t.Errorf("args %v, want git status --short", cmd.Args)
	}
	if !slices.Contains(cmd.Env, "TODD_TEST_KEPT=yes") {
		t.Error("the process's env is not in the command's")
	}
}
