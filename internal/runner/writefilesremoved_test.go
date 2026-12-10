package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// WriteFiles cannot express a removal: for Removed it returns an error and
// writes nothing as that file's content (#1224).
func TestWriteFilesRemoved(t *testing.T) {
	dir := t.TempDir()

	err := WriteFiles(dir, map[string][]byte{"o.json": []byte(Removed)})

	if _, serr := os.Lstat(filepath.Join(dir, "o.json")); err == nil || !os.IsNotExist(serr) {
		t.Errorf("err %v, o.json: %v; want an error and no file", err, serr)
	}
}
