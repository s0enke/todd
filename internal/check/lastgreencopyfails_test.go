package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// With no map, a HEAD tree that can't be copied leaves the last green's
// test packages unknown: a problem (Q128, #1684).
func TestLastGreenTestPackagesOfATreeThatCantBeCopied(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir() // no repository: git lists nothing
	fixture.WriteFile(t, root+"/fixture/fixture.toy", "#toy:testing\nseed() {\n\techo 1\n}\n")

	got, problem := lastGreenTestPackages(git.Adapter{}, toy.Toy{}, toy.Toy{}, runner.LoadConfig(), root)

	if problem == "" {
		t.Errorf("got %q and no problem, want a problem", got)
	}
}
