package git

import "testing"

// No repo, no files to put back.
func TestOffHeadOutsideARepoNamesNone(t *testing.T) {
	if got := OffHead(t.TempDir()); len(got) != 0 {
		t.Errorf("OffHead = %q, want none", got)
	}
}
