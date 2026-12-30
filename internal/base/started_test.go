package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// startVendor is toy with a vendor folder.
type startVendor struct{ toy.Toy }

func (startVendor) Vendor() (dir, lock string) { return "vendor", "toy.lock" }

// DiskFiles are the files the record lists, with their content: outside a
// repository the vendor folder is left out (#2044).
func TestDiskFiles(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFiles(t, root, map[string]string{"calc.toy": add, "notes.md": "notes", "vendor/dep.toy": sub})

	got := DiskFiles(noRepoAt(t, root), startVendor{}, root)

	if want := map[string]string{"calc.toy": add, "notes.md": "notes"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
