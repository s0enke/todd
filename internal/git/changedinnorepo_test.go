package git

import (
	"strings"
	"testing"
)

// Outside a repo, the first command of ChangedIn fails: the error names it and
// holds git's message (#2162, from the review of #2169).
func TestChangedInGivesTheErrorOfRevParse(t *testing.T) {
	names, err := Adapter{}.ChangedIn(t.TempDir(), "HEAD", "HEAD", t.TempDir())

	if names != nil || err == nil || !strings.Contains(err.Error(), "rev-parse") || !strings.Contains(err.Error(), "fatal: ") {
		t.Errorf("got %q, %v; want an error of rev-parse with git's message", names, err)
	}
}
