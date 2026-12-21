package fixture

import (
	"fmt"
	"path/filepath"
	"testing"
)

// recorded counts the Helper calls of the test it wraps and records a
// Fatalf instead of ending it.
type recorded struct {
	testing.TB
	helpers int
	fatal   string
}

func (r *recorded) Helper() { r.helpers++ }

func (r *recorded) Fatalf(format string, args ...any) { r.fatal = fmt.Sprintf(format, args...) }

// WriteFiles, Git and GitRaw are test helpers: a failure in them is
// reported at the caller's line. GitRaw fails the test when git fails.
func TestGitHelpers(t *testing.T) {
	dir := Committed(t, map[string]string{"f": "x\n"})
	w, g, r, bad := &recorded{TB: t}, &recorded{TB: t}, &recorded{TB: t}, &recorded{TB: t}

	WriteFiles(w, dir, map[string]string{"g": ""})
	top := Git(g, dir, "rev-parse", "--show-toplevel")
	GitRaw(r, dir, "rev-parse", "HEAD")
	GitRaw(bad, dir, "no-such-command")

	if want, _ := filepath.EvalSymlinks(dir); top != want {
		t.Errorf("Git ran in %s, want %s", top, want)
	}
	if w.helpers != 2 || g.helpers != 2 || r.helpers != 1 {
		t.Errorf("Helper calls: WriteFiles %d, Git %d, GitRaw %d (with the helpers they call); want 2, 2, 1", w.helpers, g.helpers, r.helpers)
	}
	if bad.fatal == "" {
		t.Error("GitRaw with a failing git: the test did not fail")
	}
}
