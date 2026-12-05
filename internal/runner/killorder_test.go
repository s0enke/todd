package runner

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// leaderGone says whether the group of the process whose pid is in pidFile
// has lost its leader: the run's sh, reaped by Wait.
func leaderGone(pidFile string) bool {
	b, _ := os.ReadFile(pidFile)
	stat, err := os.ReadFile("/proc/" + strings.TrimSpace(string(b)) + "/stat")
	if len(b) == 0 || err != nil {
		return false
	}
	_, rest, _ := strings.Cut(string(stat), ") ")
	fields := strings.Fields(rest) // state, ppid, pgrp, …
	pgrp, _ := strconv.Atoi(fields[2])
	return errors.Is(syscall.Kill(pgrp, 0), syscall.ESRCH)
}

// afterLeaderGone is a limit's timer that fires once leaderGone: Wait's
// pipe timer started before the run's SIGTERM.
func afterLeaderGone(t *testing.T, pidFile string) func(time.Duration) <-chan time.Time {
	return func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time)
		go func() {
			for !leaderGone(pidFile) {
				select {
				case <-t.Context().Done():
					return
				case <-time.After(10 * time.Millisecond):
				}
			}
			close(ch)
		}()
		return ch
	}
}

// A run stopped at its limit gets its group killed before Wait closes its
// pipes (#940): a process that ignores SIGTERM and holds the pipes dies,
// even when the run's sh exited first, so Wait's pipe timer runs ahead of
// the kill grace.
func TestRunWithinKillsTheGroupBeforeThePipesClose(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	e := Exec{After: afterLeaderGone(t, pidFile), KillGrace: 100 * time.Millisecond} // a short wait (#996)

	_, _, timedOut, err := e.RunWithin(t.TempDir(), time.Minute, []string{"sh", "-c", `trap "" TERM; sleep 60 & echo $! > "$1"`, "sh", pidFile})

	b, _ := os.ReadFile(pidFile)
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	t.Cleanup(func() {
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	if !timedOut || err != nil {
		t.Errorf("timed out %v, err %v; want timed out", timedOut, err)
	}
	if pid == 0 || !gone(pid, time.Second) {
		t.Errorf("the sleep (pid %d) is alive after the run returned", pid)
	}
}
