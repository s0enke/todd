package runner

import (
	"os"
	"strings"
	"testing"
	"time"
)

// fireNow is an Exec.After timer that has already fired, so a run hits its
// limit at once instead of on the real clock (#817, #1081).
func fireNow(time.Duration) <-chan time.Time {
	ch := make(chan time.Time)
	close(ch)
	return ch
}

// afterFileHas is an Exec.After timer that fires once the file at path holds s,
// so a run hits its limit as soon as the test can see it has started (#1081).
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

// waitsForAlone fails the test if done closes before a run waits for Alone: a
// writer waiting on Alone makes TryRLock fail, which the test can see at once
// instead of waiting a second on the real clock (#1081).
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
