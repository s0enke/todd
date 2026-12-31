package check

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A checkpoint builds the map of HEAD without a git worktree of it (#562):
// where git cannot add one, the map is still of HEAD's files, not the
// dirty tree's.
func TestHeadMapNeedsNoWorktree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, ".git", "worktrees"), "a file: git cannot add a worktree")
	c := runner.LoadConfig()
	c.Base = "HEAD"

	headMap(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root)

	head, ok := runwire.Kept.Head(root)
	sum := sha256.Sum256([]byte(calc))
	if !ok || head.Tree.Files["calc.toy"] != hex.EncodeToString(sum[:]) {
		t.Errorf("map of HEAD has calc.toy %q (found %v), want HEAD's", head.Tree.Files["calc.toy"], ok)
	}
}
