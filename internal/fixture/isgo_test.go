package fixture

import "testing"

// IsGo calls a .go file code and any other file not.
func TestIsGo(t *testing.T) {
	for path, want := range map[string]bool{"a.go": true, "d/a_test.go": true, "README.md": false, "go.mod": false} {
		if got := IsGo(path); got != want {
			t.Errorf("IsGo(%q) = %v, want %v", path, got, want)
		}
	}
}
