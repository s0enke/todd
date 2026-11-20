package runner

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Past the limit, or the check's deadline (Until) if that comes first, the
// command's whole process group gets SIGTERM: timedOut, no stdout (#843).
// The command's TERM trap marks that the signal came; the limit fires once
// the trap is set, and what limit RunWithin asked for is noted, so no wall
// time is measured: a lost SIGTERM leaves no mark.
func TestRunWithinTermsTheGroup(t *testing.T) {
	for name, c := range map[string]struct {
		e     Exec
		limit time.Duration
	}{
		"the limit":    {Exec{}, 200 * time.Millisecond},
		"the deadline": {Exec{Until: time.Now().Add(200 * time.Millisecond)}, 10 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			ready, termed := filepath.Join(dir, "ready"), filepath.Join(dir, "termed")
			var mu sync.Mutex
			var asked time.Duration
			e := c.e
			e.After = func(d time.Duration) <-chan time.Time {
				mu.Lock()
				asked = d
				mu.Unlock()
				ch := make(chan time.Time)
				go func() {
					for {
						if _, err := os.Stat(ready); err == nil {
							close(ch)
							return
						}
						select {
						case <-t.Context().Done():
							return
						case <-time.After(10 * time.Millisecond):
						}
					}
				}()
				return ch
			}

			out, exit, timedOut, err := e.RunWithin(t.TempDir(), c.limit, []string{"sh", "-c", `trap ': > "$1"; exit 0' TERM; : > "$2"; sleep 20 & wait`, "sh", termed, ready})

			_, statErr := os.Stat(termed)
			mu.Lock()
			defer mu.Unlock()
			if !timedOut || out != nil || exit != 0 || err != nil || statErr != nil || asked > 200*time.Millisecond {
				t.Errorf("got %q, exit %d, timed out %v, error %v, termed %v, limit %v; want timed out by SIGTERM within 200ms", out, exit, timedOut, err, statErr == nil, asked)
			}
		})
	}
}
