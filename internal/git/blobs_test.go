package git

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Blobs gives git's blob at rev of each name it has one of, byte for byte,
// and none of a dir, a name it lacks (with spaces too) or a name with a
// newline, which the batch can't ask for (#1624).
func TestBlobs(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n\nb", "d/x.txt": "x\n", "c.txt": "c\n", "n\nl.txt": "n\n"})

	got := Adapter{}.Blobs(root, "HEAD", []string{"a.txt", "d", "n\nl.txt", "a b", "c.txt", "e f"})

	want := map[string]string{"a.txt": "a\n\nb", "c.txt": "c\n"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Without a commit there is no rev, and Blobs gives none: the index's
// blob is no commit's (#1624).
func TestBlobsWithoutARev(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "a\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	if got := (Adapter{}).Blobs(root, "", []string{"a.txt"}); len(got) != 0 {
		t.Errorf("got %q, want none", got)
	}
}
