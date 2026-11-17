package corpus

import (
	"errors"
	"os"
	"path/filepath"
)

// Dir is the corpus dir of the module the working dir is in: its
// testdata/corpus, found by walking up to go.mod.
func Dir() (string, error) {
	dir, err := os.Getwd()
	for ; err == nil; dir = filepath.Dir(dir) {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return filepath.Join(dir, "testdata", "corpus"), nil
		}
		if dir == filepath.Dir(dir) {
			err = errors.New("no go.mod at or above the working dir")
		}
	}
	return "", err
}
