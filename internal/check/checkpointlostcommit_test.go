package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// askedAt is git, and counts the reads of name at the revision rev.
type askedAt struct {
	git.Adapter
	rev, name string
	asked     *int
}

func (a askedAt) File(root, rev, name string) ([]byte, error) {
	if rev == a.rev && name == a.name {
		*a.asked++
	}
	return a.Adapter.File(root, rev, name)
}

// The record of the last green names a commit that git has deleted, and holds
// no content of a.txt, which changed since. That is no failure of git: the
// checkpoint gives the verdict of the change (#2162). The changed production
// file makes it read the last green.
func TestCheckpointWithALostCommitInTheRecord(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	files := map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"a.txt":         "1\n",
	}
	root := fixture.Committed(t, files)
	files["a.txt"] = "0\n" // the last green's, which HEAD does not have
	record, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	record.Head = strings.Repeat("1", 40)
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if _, err := base.LastGreenFile(git.Adapter{}, root, record, "a.txt"); err == nil {
		t.Fatal("the record holds the content of a.txt: the test asks for no lost commit")
	}
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")
	weakened := strings.Replace(files["calc_test.toy"], "[ \"$(add 2 3)\" = 5 ]", "add 2 3 >/dev/null", 1)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), weakened)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# note\n"+files["calc.toy"])
	asked := 0

	got := CheckTree(runwire.Broker, runwire.Kept, askedAt{rev: record.Head, name: "a.txt", asked: &asked}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD")

	if asked == 0 {
		t.Error("the checkpoint did not ask for a.txt at the lost commit")
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want test-weakened", got)
	}
}
