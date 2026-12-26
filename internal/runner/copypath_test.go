package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// CopyPath copies a folder of root without the files listed there, and reads
// no listed file, here one that is not on disk (#1963, Q78). Its error names
// the path from root.
func TestCopyPath(t *testing.T) {
	root, dst := t.TempDir(), t.TempDir()
	if err := os.CopyFS(root, fstest.MapFS{"d/gen/a": {}, "d/gen/sub/b": {}, "d/gen/c": {}}); err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{"d/gen/sub/b": true, "d/env": true}

	if err := CopyPath(root, "d/gen", filepath.Join(dst, "gen"), listed); err != nil {
		t.Error(err)
	}
	if err := CopyPath(root, "d/env", filepath.Join(dst, "env"), listed); err != nil {
		t.Errorf("a listed file: %v, want none", err)
	}
	if err := CopyPath(root, "d/gone", filepath.Join(dst, "gone"), listed); err == nil || !strings.Contains(err.Error(), " d/gone:") {
		t.Errorf("a file not on disk: %v, want an error that names d/gone", err)
	}

	for file, want := range map[string]bool{"gen/a": true, "gen/c": true, "gen/sub/b": false} {
		if _, err := os.Lstat(filepath.Join(dst, file)); (err == nil) != want {
			t.Errorf("%s copied: %v, want %v", file, err == nil, want)
		}
	}
}
