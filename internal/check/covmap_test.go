package check

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// The map of HEAD is the map of the clean tree (#194), even when the latest
// map, of a dirty tree, needs no unit to run again for it: no test runs mul.
func TestHeadMapIsOfTheCleanTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(mul string) string {
		return "add() {\n\techo $(($1 + $2))\n}\nmul() {\n\techo $((" + mul + "))\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc("$1 * $2"),
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	l, c := toy.Toy{}, runner.LoadConfig()
	if _, problem := testrun.UnitsMap(runwire.Broker.For(git.Adapter{}, l, c), root, nil); problem != "" {
		t.Fatal(problem)
	}
	if _, problem := testrun.UnitsMap(runwire.Broker.For(git.Adapter{}, l, c), root, map[string]string{"calc.toy": calc("$2 * $1")}); problem != "" {
		t.Fatal(problem)
	}

	if _, problem := result.BeforeOf(runwire.Kept, git.Adapter{}, l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}

	head, ok := runwire.Kept.Head(root)
	sum := sha256.Sum256([]byte(calc("$1 * $2")))
	if !ok || head.Tree.Files["calc.toy"] != hex.EncodeToString(sum[:]) {
		t.Errorf("map of HEAD has calc.toy %q (found %v), want the clean tree's", head.Tree.Files["calc.toy"], ok)
	}
}

// A test edit on a clean tree that ends red saves the map of HEAD too
// (#259), so the production edit after it runs only the tests it affects;
// one that ends amber builds none (#621).
func TestTestEditOnCleanTreeSavesHeadMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	mulTest := ". ./calc.toy\ntest_mul() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "mul_test.toy", mulTest)

	if v.Verdict != "allow" {
		t.Fatalf("test edit: %+v", v)
	}
	if _, ok := runwire.Kept.Head(root); !ok {
		t.Error("no map of HEAD after a test edit on a clean tree")
	}
}

// A checkpoint on a dirty tree with no map of HEAD builds it in a git
// worktree of HEAD (#286), so it runs only the tests the change affects.
// test_other leaves a marker file when it runs outside the map's coverage
// runs.
func TestCheckpointBuildsHeadMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	mark := filepath.Join(t.TempDir(), "other-ran")
	t.Setenv("TODD_MARK", mark)
	root := fixture.Committed(t, map[string]string{
		"calc.toy":       "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":  ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"other_test.toy": "test_other() {\n\t[ -n \"$toy_trace\" ] && return 0\n\t: > \"$TODD_MARK\"\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if v.Verdict != "allow" {
		t.Fatalf("checkpoint: %+v", v)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("test_other ran, want only the tests the change affects")
	}
}

// The map of HEAD a checkpoint builds holds the files git ignores, as the
// tree it judges does (#286): an ignored .env is no change that runs every
// test.
func TestCheckpointHeadMapHasIgnoredFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		".gitignore":    ".env\n",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, ".env"), "SECRET=x\n")
	c := runner.LoadConfig()
	c.Base = "HEAD"

	headMap(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root)

	if head, ok := runwire.Kept.Head(root); !ok || head.Tree.Files[".env"] == "" {
		t.Errorf("map of HEAD (found %v) has files %v, want .env among them", ok, head.Tree.Files)
	}
}

// A checkpoint keeps the map of HEAD it finds (#286): headMap builds one
// only when there is none.
func TestCheckpointKeepsHeadMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: covermap.Tree{Files: map[string]string{"kept": "x"}}}); err != nil {
		t.Fatal(err)
	}

	headMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root)

	if head, _ := runwire.Kept.Head(root); head.Tree.Files["kept"] != "x" {
		t.Errorf("map of HEAD has files %v, want the one saved before", head.Tree.Files)
	}
}

// A checkpoint that cannot make the worktree of HEAD still answers (#286).
// Without a temp dir there is no shadow copy either: todd's error.
func TestCheckpointWithoutTempDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if v.Cause != "todd-error" {
		t.Errorf("got %+v, want todd-error", v)
	}
}
