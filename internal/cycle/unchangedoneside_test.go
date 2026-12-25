package cycle

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
)

// oneChanged is a port whose one changed file is notes.toy, which File
// answers with content and err; any other question panics.
type oneChanged struct {
	vcs.VCS
	content string
	err     error
}

func (oneChanged) Changed(string, string) ([]string, bool) { return []string{"notes.toy"}, true }

func (o oneChanged) File(string, string, string) ([]byte, error) { return []byte(o.content), o.err }

// A file on one side only, or one that a side cannot read, is not
// unchanged code (#1713). A toy file with only comments has the shape of an
// empty one, so its shape does not tell.
func TestCodeUnchangedSinceNeedsBothSides(t *testing.T) {
	comments := "# a note\n"
	onDisk := func(t *testing.T, path string) { fixture.WriteFile(t, path, comments) }
	for _, c := range []struct {
		name      string
		base      oneChanged
		disk      func(t *testing.T, path string)
		unchanged bool
	}{
		{"on both sides", oneChanged{content: "# an older note\n"}, onDisk, true},
		{"new since the base", oneChanged{err: fs.ErrNotExist}, onDisk, false},
		{"deleted since the base", oneChanged{content: comments}, func(*testing.T, string) {}, false},
		{"the base cannot be read", oneChanged{err: errors.New("failed")}, onDisk, false},
		{"the disk cannot be read", oneChanged{content: comments}, func(t *testing.T, path string) { // a dir: no file to read, but there
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			c.disk(t, filepath.Join(root, "notes.toy"))

			if got := CodeUnchangedSince(c.base, toy.Toy{}, root, "HEAD"); got != c.unchanged {
				t.Errorf("got %v, want %v", got, c.unchanged)
			}
		})
	}
}
