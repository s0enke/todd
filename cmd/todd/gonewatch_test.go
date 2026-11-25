package main

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// The hook's client is gone once a signal comes or the hook's parent is
// no longer the one it started with (#934): the watch's channel closes.
// While neither happens, it stays open.
func TestGoneWatch(t *testing.T) {
	for _, row := range []struct {
		name   string
		signal bool
		ppids  []int // what ppid answers, in turn; the last one from then on
		closes bool
	}{
		{"a signal", true, []int{10}, true},
		{"the parent is gone", false, []int{10, 10, 1}, true},
		{"neither", false, []int{10}, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			sigs := make(chan os.Signal, 1)
			asked := 0
			ppid := func() int {
				p := row.ppids[min(asked, len(row.ppids)-1)]
				asked++
				return p
			}

			done := goneWatch(sigs, ppid, 5*time.Millisecond)
			if row.signal {
				sigs <- syscall.SIGTERM
			}

			select {
			case <-done:
				if !row.closes {
					t.Error("closed, want open")
				}
			case <-time.After(500 * time.Millisecond):
				if row.closes {
					t.Error("open after 500 ms, want closed")
				}
			}
		})
	}
}
