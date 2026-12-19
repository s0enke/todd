package check

import (
	"errors"
	"strings"
	"testing"
)

// A put-back that fails is a todd-error; one that worked keeps its reason
// (moved for #1545).
func TestBashPutBackFailureIsAToddError(t *testing.T) {
	if got := putBackReason("a_test.go put back: why", errors.New("git restore failed")); !strings.HasPrefix(got, "todd-error: ") || !strings.Contains(got, "git restore failed") {
		t.Errorf("reason %q, want a todd-error with git's error", got)
	}
	if got := putBackReason("a_test.go put back: why", nil); got != "a_test.go put back: why" {
		t.Errorf("reason %q, want the put-back's", got)
	}
}
