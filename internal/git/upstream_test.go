package git

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The upstream base is git's merge base of HEAD with its upstream (#1254):
// a clone's HEAD is its upstream's; a repo with no upstream has none.
func TestUpstreamBase(t *testing.T) {
	origin := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.Command("git", "clone", "-q", origin, clone).CombinedOutput(); err != nil {
		t.Fatalf("git clone: %v\n%s", err, out)
	}
	head, err := exec.Command("git", "-C", clone, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}

	if got, want := (Adapter{}).UpstreamBase(clone), strings.TrimSpace(string(head)); got != want {
		t.Errorf("UpstreamBase of the clone = %q, want HEAD %q", got, want)
	}
	if got := (Adapter{}).UpstreamBase(origin); got != "" {
		t.Errorf("UpstreamBase without an upstream = %q, want none", got)
	}
}
