package check

import "github.com/s0enke/todd/internal/lang"

// removalTests says whether a test edit from old to new only deletes
// inside the tests a removal broke (#1001), by name in broken.
func removalTests(l lang.Language, broken map[string]bool, old, new []byte) bool {
	return false
}
