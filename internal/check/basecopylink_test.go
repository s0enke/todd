package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// linkTo makes at a link to to, in place of what is there.
func linkTo(t *testing.T, at, to string) {
	t.Helper()
	if err := os.RemoveAll(at); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(to, at); err != nil {
		t.Fatal(err)
	}
}

// has fails t unless path is a regular file with content.
func has(t *testing.T, path, content string) {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		t.Errorf("%s: %v, %v; want a regular file", path, fi, err)
	}
	if b, err := os.ReadFile(path); string(b) != content {
		t.Errorf("%s = %q, %v; want %q", path, b, err, content)
	}
}

// A file and a directory of the base that are links to outside the project
// now: the copy has the base's files, and what the links point to stays
// (#1534).
func TestBaseCopyReplacesLinks(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "a\n", "d/x.toy": "x\n"})
	outside := t.TempDir()
	fixture.WriteFile(t, filepath.Join(outside, "calc.toy"), "now\n")
	fixture.WriteFile(t, filepath.Join(outside, "d", "x.toy"), "now\n")
	linkTo(t, filepath.Join(root, "calc.toy"), filepath.Join(outside, "calc.toy"))
	linkTo(t, filepath.Join(root, "d"), filepath.Join(outside, "d"))

	dir, done, problem := baseCopy(git.Adapter{}, toy.Toy{}, root, "HEAD")

	if problem != "" {
		t.Fatalf("problem %q", problem)
	}
	defer done()
	has(t, filepath.Join(dir, "calc.toy"), "a\n")
	has(t, filepath.Join(dir, "d", "x.toy"), "x\n")
	has(t, filepath.Join(outside, "calc.toy"), "now\n")
	has(t, filepath.Join(outside, "d", "x.toy"), "now\n")
}

// A checkpoint of a change to a test only, which is a link to a file
// outside the project now, leaves that file as it is (#1534).
func TestCheckpointLeavesTheTargetOfALink(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2m")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir()) // the cache on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	checks := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":   "add() {\n\techo $(($1 + $2))\n}\n",
		"a_test.toy": checks,
	})
	now := checks + "test_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
	outside := filepath.Join(t.TempDir(), "a_test.toy")
	fixture.WriteFile(t, outside, now)
	linkTo(t, filepath.Join(root, "a_test.toy"), outside)

	got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
	has(t, outside, now)
}
