package main

import "testing"

// uncovered drops each -cover from GOFLAGS and keeps the other flags in
// their order, one space apart (#1634).
func TestUncovered(t *testing.T) {
	for _, c := range []struct{ goflags, want string }{
		{"-trimpath -cover -mod=mod", "-trimpath -mod=mod"},
		{"-cover", ""},
		{"-cover -tags=php -cover", "-tags=php"},
		{"", ""},
	} {
		if got := uncovered(c.goflags); got != c.want {
			t.Errorf("uncovered(%q) = %q, want %q", c.goflags, got, c.want)
		}
	}
}
