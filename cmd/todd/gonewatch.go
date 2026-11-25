package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"
)

// goneWatch's channel closes once the hook's client is gone (#934): a
// signal comes on sigs, or ppid, asked every so often, is no longer the
// parent the hook started with, as when the client killed the sh that
// ran todd. A hook whose check runs past its client's timeout stops then.
func goneWatch(sigs <-chan os.Signal, ppid func() int, every time.Duration) <-chan struct{} {
	done := make(chan struct{})
	first := ppid()
	go func() {
		defer close(done)
		for {
			select {
			case <-sigs:
				return
			case <-time.After(every):
				if ppid() != first {
					return
				}
			}
		}
	}()
	return done
}

// goneEvery is how often the hook asks whether its parent is still there.
const goneEvery = 250 * time.Millisecond

// hookGone is goneWatch of this process: SIGTERM, SIGINT or SIGHUP no
// longer kill it, they stop its check, as its parent going does.
func hookGone() <-chan struct{} {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	return goneWatch(sigs, os.Getppid, goneEvery)
}
