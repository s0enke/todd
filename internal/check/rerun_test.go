package check

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant run that times out may only have been slow under load (#397): it
// runs once more, alone, and that run's result stands. A mutant that hangs
// times out again and stays caught.
func TestTimeoutRunsAgainAlone(t *testing.T) {
	for _, tc := range []struct {
		name         string
		again, want  lang.Result
		cause, wantC string
	}{
		{"slow under load", lang.Green, lang.Green, "", ""},
		{"hangs", lang.Amber, lang.Amber, "timeout", "timeout"},
	} {
		calls := 0
		r, cause, _, _ := rerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
			calls++
			if calls == 1 {
				return lang.Amber, "timeout", nil, ""
			}
			return tc.again, tc.cause, nil, ""
		})
		if r != tc.want || cause != tc.wantC || calls != 2 {
			t.Errorf("%s: got %v %q after %d runs, want %v %q after 2", tc.name, r, cause, calls, tc.want, tc.wantC)
		}
	}

	calls := 0
	if r, _, _, _ := rerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
		calls++
		return lang.Red, "", nil, ""
	}); r != lang.Red || calls != 1 {
		t.Errorf("a run that did not time out: got %v after %d runs, want red after 1", r, calls)
	}

	var running, most atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			first := true
			rerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
				n := running.Add(1)
				defer running.Add(-1)
				if !first && n > most.Load() {
					most.Store(n)
				}
				time.Sleep(10 * time.Millisecond)
				if first {
					first = false
					return lang.Amber, "timeout", nil, ""
				}
				return lang.Green, "", nil, ""
			})
		}()
	}
	wg.Wait()
	if most.Load() != 1 {
		t.Errorf("a rerun ran beside %d other runs, want alone", most.Load()-1)
	}
}
