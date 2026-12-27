package corpus

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// IDs lists the scenarios by the paths of their files, catalogue/<id>.yaml,
// and opens none of them: a link to nowhere, which no open or stat gets
// through, is listed as well (#1527). They are sorted as ids, where
// red-prod/ comes before red/, unlike the folders. A file that is no
// scenario's is an error that names it.
func TestScenarioIDs(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"catalogue/red/b.yaml":      "{",
		"catalogue/red-prod/c.yaml": "{",
	})
	if err := os.Symlink("nowhere", filepath.Join(dir, "catalogue/red/a.yaml")); err != nil {
		t.Fatal(err)
	}

	ids, err := IDs(dir)

	if want := []string{"red-prod/c", "red/a", "red/b"}; err != nil || !slices.Equal(ids, want) {
		t.Errorf("got %v, %v; want %v", ids, err, want)
	}
	for _, stray := range []string{"catalogue/red/notes.md", "catalogue/top.yaml", "catalogue/red/deep/d.yaml"} {
		dir := t.TempDir()
		put(t, dir, map[string]string{"catalogue/red/a.yaml": "{", stray: "{"})
		if _, err := IDs(dir); err == nil || !strings.Contains(err.Error(), stray) {
			t.Errorf("%s: %v, want an error that names it", stray, err)
		}
	}
	if _, err := IDs(t.TempDir()); err == nil {
		t.Error("no catalogue folder: want an error")
	}
}
