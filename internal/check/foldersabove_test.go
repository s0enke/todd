package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Of the paths above a file, only one that is a folder in root and none in
// base goes from base, and nothing behind it (#1963).
func TestFoldersAbove(t *testing.T) {
	const none, folder, file, link = "none", "folder", "file", "link"
	for name, tc := range map[string]struct {
		at, root, base string
		goes           bool
	}{
		"a link":                {"a/b", folder, link, true},
		"a link higher up":      {"a", folder, link, true},
		"a file":                {"a/b", folder, file, true},
		"a folder in both":      {"a/b", folder, folder, false},
		"a link in both":        {"a/b", link, link, false},
		"a link, none in root":  {"a/b", none, link, false},
		"a folder in root only": {"a/b", folder, none, false},
	} {
		t.Run(name, func(t *testing.T) {
			root, base, behind := t.TempDir(), t.TempDir(), t.TempDir()
			fixture.WriteFile(t, filepath.Join(behind, "b", "y"), "y\n")
			for dir, kind := range map[string]string{root: tc.root, base: tc.base} {
				at := filepath.Join(dir, tc.at)
				if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
					t.Fatal(err)
				}
				switch kind {
				case folder:
					if err := os.MkdirAll(at, 0o755); err != nil {
						t.Fatal(err)
					}
				case file:
					fixture.WriteFile(t, at, "f\n")
				case link:
					linkTo(t, at, behind)
				}
			}

			foldersAbove(root, base, filepath.Join("a", "b", "x"))

			_, err := os.Lstat(filepath.Join(base, tc.at))
			if there, want := err == nil, tc.base != none && !tc.goes; there != want {
				t.Errorf("%s is in base: %v (%v), want %v", tc.at, there, err, want)
			}
			has(t, filepath.Join(behind, "b", "y"), "y\n")
		})
	}
}
