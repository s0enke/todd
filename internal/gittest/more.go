package gittest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// IsGo is the classifier the tests give the bracket: a .go file is code.
func IsGo(path string) bool { return strings.HasSuffix(path, ".go") }

func Read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
