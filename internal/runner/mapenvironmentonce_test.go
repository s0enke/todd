package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/toy"
)

// loggedPrint is toy with a toolchain fingerprint that adds a line to log
// each time it runs.
type loggedPrint struct {
	toy.Toy
	log string
}

func (l loggedPrint) Fingerprint() []string {
	return []string{"sh", "-c", `echo run >> "$0"; echo toolchain`, l.log}
}

// A checkpoint, which has no outcome cache, runs the fingerprint once for
// all readers of a map's environment, so they agree on the map (#1833).
func TestMapEnvironmentRunsACheckpointsFingerprintOnce(t *testing.T) {
	root := t.TempDir()
	l := loggedPrint{log: filepath.Join(t.TempDir(), "log")}
	c := Config{TestTimeout: time.Minute}
	want := MapEnvironment(l, c, root)
	if err := os.Remove(l.log); err != nil {
		t.Fatal(err)
	}
	c.Checkpoint = &OutcomeCache{Lang: l, Root: root}

	first, second := MapEnvironment(l, c, root), MapEnvironment(l, c, root)

	runs, _ := os.ReadFile(l.log)
	if n := strings.Count(string(runs), "run"); n != 1 || first != want || second != want {
		t.Errorf("%d runs, environments %q and %q; want one run and %q twice", n, first, second, want)
	}
}
