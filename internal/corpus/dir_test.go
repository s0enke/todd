package corpus

import (
	"path/filepath"
	"testing"
)

// The corpus dir is the module's testdata/corpus, found from any dir below
// its go.mod; with no go.mod above, there is none.
func TestDir(t *testing.T) {
	mod, none := t.TempDir(), t.TempDir()
	put(t, mod, map[string]string{"go.mod": "module m\n", "a/b/f": ""})

	t.Chdir(filepath.Join(mod, "a", "b"))
	got, err := Dir()
	t.Chdir(none)
	_, errNone := Dir()

	if got != filepath.Join(mod, "testdata", "corpus") || err != nil || errNone == nil {
		t.Errorf("got %q, %v; with no go.mod %v; want %s/testdata/corpus, an error with none", got, err, errNone, mod)
	}
}
