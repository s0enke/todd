package main

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// A SIGTERM to the hook closes its gone channel instead of killing it, so
// the check stops and cleans up (#934).
func TestHookGoneOnSIGTERM(t *testing.T) {
	done := hookGone()

	_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Error("open 2 s after a SIGTERM, want closed")
	}
}
