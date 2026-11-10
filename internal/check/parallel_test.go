package check

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/runner"
)

// parallel calls every job, at most limit at a time, and as many as that
// when there are enough jobs: a mutant's run mostly waits for its tools.
func TestParallelRunsUpToLimit(t *testing.T) {
	const n, limit = 4, 2
	var mu sync.Mutex
	active, most := 0, 0
	ran := make([]bool, n)
	full := make(chan struct{})
	var once sync.Once
	runner.Parallel(n, limit, func(i int) {
		mu.Lock()
		active++
		most = max(most, active)
		ran[i] = true
		if active == limit {
			once.Do(func() { close(full) })
		}
		mu.Unlock()
		select { // hold the slot until limit jobs run, or give up
		case <-full:
		case <-time.After(time.Second):
		}
		time.Sleep(10 * time.Millisecond)
		mu.Lock()
		active--
		mu.Unlock()
	})
	if most != limit || slices.Contains(ran, false) {
		t.Errorf("at most %d at once, ran %v; want %d at once, all ran", most, ran, limit)
	}
}
