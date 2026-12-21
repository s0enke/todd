package runner

import (
	"testing"
	"time"
)

// A run needs nothing on PATH for its group's watcher (#934): with an empty
// PATH, a run of a command named by its path runs to its end.
func TestRunWatcherNeedsNoPath(t *testing.T) {
	out, _, _, err := Exec{Env: []string{"PATH="}}.RunWithin(t.TempDir(), time.Minute, []string{"/bin/sh", "-c", "/bin/sleep 0.2; echo hi"})

	if string(out) != "hi\n" || err != nil {
		t.Errorf("got %q, %v; want hi", out, err)
	}
}
