package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// treeWith is the id of the tree of root's HEAD with files set to their
// content; the project's disk and index are HEAD's again after it.
func treeWith(t *testing.T, root string, files map[string]string) string {
	t.Helper()
	fixture.WriteFiles(t, root, files)
	fixture.Git(t, root, "add", "-A")
	tree := strings.TrimSpace(fixture.Git(t, root, "write-tree"))
	fixture.Git(t, root, "reset", "-q", "--hard")
	return tree
}

// The judged tree's own .toddignore counts, also for a file that only the
// tree has (#978): the project's disk has neither here.
func TestCheckTreeOfTakesTheTreesToddignore(t *testing.T) {
	root := treeOfProject(t, nil)
	files := map[string]string{
		"calc.toy": "add() {\n\techo $(($2 + $1))\n}\n",
		"gen.toy":  "gen() {\n\techo untested\n}\n",
	}
	listed := map[string]string{".toddignore": "gen.toy\n", "calc.toy": files["calc.toy"], "gen.toy": files["gen.toy"]}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})

	if got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "HEAD", treeWith(t, root, files)); got.Verdict != "deny" || !strings.Contains(got.Reason, "gen.toy") {
		t.Errorf("no .toddignore: got %s %q (%s), want a deny that names gen.toy", got.Verdict, got.Cause, got.Reason)
	}
	if got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "HEAD", treeWith(t, root, listed)); got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("gen.toy in the tree's .toddignore: got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}

// A project below the top of its repo is judged against the base's files as
// they are below the top (#978): on the changed lines only, not the untested
// mul.
func TestCheckTreeOfProjectBelowTheRepoTop(t *testing.T) {
	top := subdirProject(t, "add() {\n\techo $(($1 + $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n")
	tree := treeWith(t, top, map[string]string{"sub/calc.toy": "add() {\n\techo $(($2 + $1))\n}\nmul() {\n\techo $(($1 * $2))\n}\n"})

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), filepath.Join(top, "sub"), "HEAD", tree)

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}

// A tree with no file of the project gets the verdict of a checkout of it,
// where the project's dir is empty (#978): git's own checkout keeps the dir
// it runs in.
func TestCheckTreeOfATreeWithoutTheProjectsFiles(t *testing.T) {
	top := subdirProject(t, "add() {\n\techo $(($1 + $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(top, "other.txt"), "o\n")
	fixture.Git(t, top, "add", "other.txt")
	fixture.Git(t, top, "commit", "-qm", "other")
	fixture.Git(t, top, "rm", "-rq", "--cached", "sub")
	tree := fixture.Git(t, top, "write-tree")
	fixture.Git(t, top, "reset", "-q", "--hard")
	sub := filepath.Join(top, "sub")
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, sub, "HEAD", tree)

	if err := os.RemoveAll(sub); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if want := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, sub, "HEAD"); got.Verdict != want.Verdict || got.Cause != want.Cause {
		t.Errorf("got %s %q (%s), want the checkout's %s %q (%s)", got.Verdict, got.Cause, got.Reason, want.Verdict, want.Cause, want.Reason)
	}
}

// Each end of a check of a tree-ish leaves no temp file and no cache of the
// judged dir, which no later check would use (#978).
func TestCheckTreeOfLeavesNothingBehind(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cache dir on macOS: not the user's
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := treeOfProject(t, nil)
	tree := treeWith(t, root, map[string]string{"calc.toy": "add() {\n\techo $(($2 + $1))\n}\n"})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_CACHE=" + t.TempDir()}) // the outcomes of all projects: not among the projects' caches
	t.Setenv("TMPDIR", t.TempDir())
	own, err := cachedir.Path(root, "x")
	if err != nil {
		t.Fatal(err)
	}
	absent := strings.Repeat("a", 40)
	for _, args := range [][2]string{{"HEAD", tree}, {"HEAD", "nope"}, {"nope", tree}, {absent, tree}} {
		CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, args[0], args[1])

		if left, _ := os.ReadDir(os.TempDir()); len(left) != 0 {
			t.Errorf("%v leaves %v", args, left)
		}
		caches, _ := os.ReadDir(filepath.Dir(filepath.Dir(own)))
		for _, d := range caches {
			if d.Name() != filepath.Base(filepath.Dir(own)) {
				t.Errorf("%v leaves the cache %s, which is not the project's", args, d.Name())
			}
		}
	}
}

// A full object id that the repo does not have is no base (#978): git knows
// it by its form only.
func TestCheckTreeOfAnAbsentBaseId(t *testing.T) {
	root := treeOfProject(t, nil)
	absent := strings.Repeat("a", 40)

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, absent, "HEAD")

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, absent) {
		t.Errorf("got %s %q (%s), want deny todd-error naming the id", got.Verdict, got.Cause, got.Reason)
	}
}
