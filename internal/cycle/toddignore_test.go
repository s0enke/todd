package cycle

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// Rev.ChangedBy drops the files .toddignore lists, so one it excludes is no
// change even without a record (#1082): the base is then a Rev, and an
// untracked toddignored file would otherwise count as new. git's own
// --exclude-standard follows .gitignore, not .toddignore.
func TestRevChangedDropsToddignored(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "notes/\n", "calc.toy": "x=1\n"})
	for name, content := range map[string]string{"new.toy": "y=1\n", "notes/x.toy": "z=1\n"} {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := Rev("HEAD").ChangedBy(toddignore.VCS, root)

	slices.Sort(got)
	if want := []string{"new.toy"}; !slices.Equal(got, want) {
		t.Errorf("Changed = %v, want %v (notes/x.toy is .toddignored)", got, want)
	}
}
