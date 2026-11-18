package golang

import (
	"strings"
	"testing"
)

// A comment right after a test's closing brace is outside the test, so
// NonTests keeps it.
func TestNonTestsKeepsACommentRightAfterATest(t *testing.T) {
	src := []byte("package p\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}// keep\n")

	got, err := (Go{}).NonTests(src)

	if err != nil || !strings.Contains(got, "// keep") {
		t.Errorf("NonTests = %q, %v; want the comment after TestA kept", got, err)
	}
}
