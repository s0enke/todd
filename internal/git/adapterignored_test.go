package git

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Ignored are the paths under root that the repo ignores: a dir ignored as
// a whole is one entry that ends in a slash (#1670).
func TestAdapterIgnoredNamesAWholeDirOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".gitignore": "gen/\nlimit.txt\n", "a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "gen", "y"), "y")
	fixture.WriteFile(t, filepath.Join(root, "limit.txt"), "5")
	fixture.WriteFile(t, filepath.Join(root, "b.txt"), "b")

	got, err := Adapter{}.Ignored(root)

	slices.Sort(got)
	if want := []string{"gen/", "limit.txt"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}
