package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// treePrint is toy with a toolchain that a file of the tree names, as go.mod
// names Go's.
type treePrint struct{ toy.Toy }

func (treePrint) Fingerprint() []string { return []string{"cat", "toolchain"} }

// The map of HEAD that a checkpoint builds holds the environment of HEAD's
// tree, also when the tree it judges names another toolchain (#1833).
func TestCheckTreeStampsHeadsMapWithHeadsToolchain(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"toolchain":     "1\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
	want := runner.MapEnvironment(treePrint{}, runner.WithProject(git.Adapter{}, c, root), root)
	fixture.WriteFile(t, filepath.Join(root, "toolchain"), "2\n")
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")

	CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, treePrint{}, c, root, "HEAD")

	head, ok := runwire.Kept.Head(root)
	if !ok || head.Tree.Environment != want {
		t.Errorf("HEAD's map (there: %v) has environment %q; want HEAD's, %q", ok, head.Tree.Environment, want)
	}
}
