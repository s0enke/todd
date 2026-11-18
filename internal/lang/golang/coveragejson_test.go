package golang

import (
	"slices"
	"testing"
)

// A coverage run prints go test -json events, so a failed test in it leaves
// its output (#802).
func TestCoverageRunPrintsEvents(t *testing.T) {
	argv, _ := Go{}.Coverage("calc", []string{"TestAdd"})

	if test := slices.Index(argv, "test"); test < 0 || !slices.Contains(argv[test:], "-json") {
		t.Errorf("argv %q, want go test with -json", argv)
	}
}
