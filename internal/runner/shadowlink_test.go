package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// linkAt makes at a link to to.
func linkAt(t *testing.T, at, to string) {
	t.Helper()
	if err := os.Symlink(to, at); err != nil {
		t.Fatal(err)
	}
}

// A path under a link in the shadow is a problem before ShadowWith changes
// anything (roborev 2128 #2): its removal would delete the file the link
// points to.
func TestShadowWithChangesNothingUnderALink(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"keep": "k\n"})
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "x"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkAt(t, filepath.Join(root, "d"), outside)

	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"d": "old\n", "d/x": Removed})
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })

	_, err := os.Stat(filepath.Join(outside, "x"))
	if problem == "" || shadow != "" || err != nil {
		t.Errorf("got shadow %q, problem %q, outside x: %v; want the problem and x kept", shadow, problem, err)
	}
}

// A file that is a link in the shadow is set as a regular file: the write
// does not go through the link (#1534).
func TestShadowWithWritesNoFileThroughALink(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"data.txt": "now\n"})
	linkAt(t, filepath.Join(root, "alias"), filepath.Join(root, "data.txt"))

	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"alias": "old\n"})
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })

	target, _ := os.ReadFile(filepath.Join(root, "data.txt"))
	alias, _ := os.ReadFile(filepath.Join(shadow, "alias"))
	if problem != "" || string(target) != "now\n" || string(alias) != "old\n" {
		t.Errorf("got problem %q, target %q, alias %q; want the target kept and alias old", problem, target, alias)
	}
}

// A write through a link to a removed file does not bring the file back
// (roborev 2128 #1): flag is a regular file, z stays removed.
func TestShadowWithKeepsARemovedFileRemoved(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"z": "new\n"})
	linkAt(t, filepath.Join(root, "flag"), "z")

	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"flag": "old\n", "z": Removed})
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })

	_, zerr := os.Lstat(filepath.Join(shadow, "z"))
	fi, ferr := os.Lstat(filepath.Join(shadow, "flag"))
	if problem != "" || !os.IsNotExist(zerr) || ferr != nil || !fi.Mode().IsRegular() {
		t.Errorf("got problem %q, z: %v, flag: %v %v; want z gone and flag a regular file", problem, zerr, fi, ferr)
	}
}
