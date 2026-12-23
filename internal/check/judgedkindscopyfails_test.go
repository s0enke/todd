package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A judged tree that can't be copied leaves a testing helper's kind unknown:
// a problem, and the last green is not asked (Q128, #1684).
func TestJudgedKindsOfATreeThatCantBeCopied(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := filepath.Join(t.TempDir(), "gone")
	asked := false

	_, problem := judgedKinds(git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, nil, func() ([]string, string) {
		asked = true
		return nil, ""
	})

	if problem == "" || asked {
		t.Errorf("got problem %q, last green asked %v; want a problem and no ask", problem, asked)
	}
}
