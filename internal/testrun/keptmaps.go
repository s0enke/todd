package testrun

import (
	"github.com/s0enke/todd/internal/covermap"
)

// KeptMaps is the port to the coverage maps kept between checks (#1597):
// the maps of a root's trees, and the map of its HEAD (#194), kept apart
// so checks of a dirty tree compare with HEAD.
type KeptMaps interface {
	// Latest is the map of root saved last.
	Latest(root string) (covermap.Taken, bool)
	// Nearest is the kept map of root whose tree differs least from now.
	Nearest(root string, now covermap.Tree) (covermap.Taken, bool)
	Save(root string, c covermap.Taken) error
	Head(root string) (covermap.Taken, bool)
	SaveHead(root string, c covermap.Taken) error
	// LastGreen is the map of root's last green tree, kept apart too.
	LastGreen(root string) (covermap.Taken, bool)
	SaveLastGreen(root string, c covermap.Taken) error
}

// CopyHead keeps root's map of HEAD as dir's too.
func CopyHead(k KeptMaps, root, dir string) {
	if head, ok := k.Head(root); ok {
		_ = k.SaveHead(dir, head)
	}
}

// HeadAsLatest keeps root's map of HEAD as the latest map of base.
func HeadAsLatest(k KeptMaps, root, base string) {
	if head, ok := k.Head(root); ok {
		_ = k.Save(base, head)
	}
}
