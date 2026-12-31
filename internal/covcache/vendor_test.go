package covcache

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/staleness"
)

// vendoredToy is toy with a vendor folder, as the PHP adapter has one.
type vendoredToy struct{ toy.Toy }

func (vendoredToy) Vendor() (dir, lock string) { return "vendor", "deps.lock" }

// The adapter's vendor folder is not the project's code: the exec prefix
// mounts or links it into the shadow copy during a run (#286).
func TestScanLeavesOutVendor(t *testing.T) {
	for name, vendor := range map[string]func(root string) error{
		"link": func(root string) error { return os.Symlink("/opt/vendor", filepath.Join(root, "vendor")) },
		"dir": func(root string) error {
			return os.MkdirAll(filepath.Join(root, "vendor", "bin"), 0o755)
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "x.txt"), []byte("x"), 0o644); err != nil { // walked after vendor
				t.Fatal(err)
			}
			if err := vendor(root); err != nil {
				t.Fatal(err)
			}
			_ = os.WriteFile(filepath.Join(root, "vendor", "bin", "codecept"), []byte("x"), 0o644) // only into the dir

			got, err := staleness.Scan(git.Adapter{}, root, vendoredToy{})

			if err != nil {
				t.Fatal(err)
			}
			if files := slices.Sorted(maps.Keys(got.Files)); !slices.Equal(files, []string{"x.txt"}) {
				t.Errorf("files %v", files)
			}
		})
	}
}
