package runner

import (
	"os"
	"strings"
	"testing"
	"time"
)

// fireNow is a limit's timer that has already fired (#1081). It fires every
// limit of a call: only for a call that runs one command.
func fireNow(time.Duration) <-chan time.Time {
	ch := make(chan time.Time)
	close(ch)
	return ch
}

// afterFileHas is a limit's timer that fires once the file at path holds s
// (#1081): for a call that runs more than one command, the slow one notes s.
func afterFileHas(t *testing.T, path, s string) func(time.Duration) <-chan time.Time {
	return func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time)
		go func() {
			for {
				if b, _ := os.ReadFile(path); strings.Contains(string(b), s) {
					close(ch)
					return
				}
				select {
				case <-t.Context().Done():
					return
				case <-time.After(5 * time.Millisecond):
				}
			}
		}()
		return ch
	}
}

// waitsForAlone fails the test with what if done closes before a run waits
// for Alone (#1081): while a writer waits on Alone, TryRLock fails.
func waitsForAlone(t *testing.T, done <-chan struct{}, what string) {
	t.Helper()
	for {
		select {
		case <-done:
			t.Error(what)
			return
		default:
		}
		if !Alone.TryRLock() {
			return
		}
		Alone.RUnlock()
		time.Sleep(time.Millisecond)
	}
}
