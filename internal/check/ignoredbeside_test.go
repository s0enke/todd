package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The ignored files come beside those git wrote (#1963): a file, a link or a
// folder that is there stays, nothing goes through a link, and a file in a
// folder that is not there gets it.
func TestCopyIgnoredKeepsWhatIsThere(t *testing.T) {
	root := t.TempDir()
	port, _ := vcstest.State{
		Ignored:     []string{"cfg", "link", "was", "d/y", "gen/x", "gen/y", "new/z"},
		IgnoredDirs: []string{"d/", "gen/"},
	}.Memory(t, root)
	for _, f := range []string{"cfg", "link", "was", "d/y", "gen/x", "gen/y", "new/z"} {
		fixture.WriteFile(t, filepath.Join(root, f), "disk\n")
	}
	outside := t.TempDir()
	fixture.WriteFile(t, filepath.Join(outside, "f"), "outside\n")
	fixture.WriteFile(t, filepath.Join(outside, "y"), "outside\n")
	dst := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dst, "cfg"), "base\n")
	fixture.WriteFile(t, filepath.Join(dst, "gen", "x"), "base\n")
	fixture.WriteFile(t, filepath.Join(dst, "was", "in"), "base\n")
	linkTo(t, filepath.Join(dst, "link"), filepath.Join(outside, "f"))
	linkTo(t, filepath.Join(dst, "d"), outside)

	if err := copyIgnored(port, toy.Toy{}, root, dst); err != nil {
		t.Error(err)
	}

	for path, want := range map[string]string{
		filepath.Join(outside, "f"):     "outside\n",
		filepath.Join(outside, "y"):     "outside\n",
		filepath.Join(dst, "cfg"):       "base\n",
		filepath.Join(dst, "gen", "x"):  "base\n",
		filepath.Join(dst, "gen", "y"):  "disk\n",
		filepath.Join(dst, "was", "in"): "base\n",
		filepath.Join(dst, "new", "z"):  "disk\n",
	} {
		has(t, path, want)
	}
	for link, want := range map[string]string{"link": filepath.Join(outside, "f"), "d": outside} {
		if to, err := os.Readlink(filepath.Join(dst, link)); to != want {
			t.Errorf("%s links to %q, %v; want %q", link, to, err, want)
		}
	}
}

// Without a temp dir no ignored file is copied (#1963), not to dst and not to
// the working dir.
func TestCopyIgnoredWithoutATempDir(t *testing.T) {
	root := t.TempDir()
	port, _ := vcstest.State{Ignored: []string{"new/z"}}.Memory(t, root)
	fixture.WriteFile(t, filepath.Join(root, "new", "z"), "disk\n")
	dst, wd := t.TempDir(), t.TempDir()
	t.Chdir(wd)
	t.Setenv("TMPDIR", filepath.Join(wd, "none"))

	if err := copyIgnored(port, toy.Toy{}, root, dst); err == nil {
		t.Error("no error, want one of the temp dir")
	}

	for _, dir := range []string{dst, wd} {
		if got, err := os.ReadDir(dir); len(got) != 0 || err != nil {
			t.Errorf("in %s: %v, %v; want nothing", dir, got, err)
		}
	}
}
