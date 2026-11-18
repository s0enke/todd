package toy

import "testing"

// A toy project's root holds toy.mod, as a Go module's holds go.mod: the
// hook finds the project by it (#770).
func TestManifest(t *testing.T) {
	if got := (Toy{}).Manifest(); got != "toy.mod" {
		t.Errorf("Manifest() = %q, want toy.mod", got)
	}
}
