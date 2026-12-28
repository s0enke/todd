package git

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A failed compare is an error with git's message, and no difference (#2163).
func TestAdapterDiffersTellsAFailure(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"changed.lock": "a\n"})
	fixture.WriteFile(t, root+"/changed.lock", "b\n")
	lost := strings.Repeat("1", 40) // rev-parse knows each full id: git diff is what fails
	for _, c := range []struct{ root, rev, message string }{
		{root, "no-such-rev", "fatal: Needed a single revision"},
		{root, lost, "fatal: bad object " + lost},
		{t.TempDir(), "HEAD", "not a git repository"},
	} {
		if got, err := (Adapter{}).Differs(c.root, c.rev, "changed.lock"); got || err == nil || !strings.Contains(err.Error(), c.message) {
			t.Errorf("at %s: got %v, %v; want an error with %q", c.rev, got, err, c.message)
		}
	}
}

// A failed list of the ignored files is an error with git's message, and no
// empty list (#2163).
func TestAdapterIgnoredTellsAFailure(t *testing.T) {
	if got, err := (Adapter{}).Ignored(t.TempDir()); len(got) != 0 || err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("outside a repo: got %q, %v; want git's message", got, err)
	}
}
