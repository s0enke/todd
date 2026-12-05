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

// A run stops when its Done closes, as at its limit: its group gets
// SIGTERM, then SIGKILL after the grace, and it returns ErrCancelled
// (#934). A sleep that ignores SIGTERM still dies.
func TestRunStopsWhenDone(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	done := make(chan struct{})
	returned := make(chan error, 1)
	e := Exec{Done: done, KillGrace: 100 * time.Millisecond} // a short wait (#996)
	go func() {
		_, _, _, err := e.RunWithin(t.TempDir(), time.Minute, []string{"sh", "-c", "trap '' TERM; echo $$ > '" + pidFile + "'; sleep 60"})
		returned <- err
	}()
	var pid int
	for end := time.Now().Add(10 * time.Second); pid == 0; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the run did not start within 10 s")
		}
		b, _ := os.ReadFile(pidFile) // not there yet: no pid
		pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })

	close(done)

	select {
	case err := <-returned:
		if !errors.Is(err, ErrCancelled) {
			t.Errorf("got %v, want ErrCancelled", err)
		}
	case <-time.After(func() time.Duration { kill, _ := e.graces(); return kill + 2*time.Second }()):
		t.Fatal("the run did not return after its Done closed")
	}
	if !gone(pid, time.Second) {
		t.Errorf("the run (pid %d) is alive after it returned", pid)
	}
}

// A run whose Done is closed already does not start (#934).
func TestRunAfterDoneDoesNotStart(t *testing.T) {
	dir := t.TempDir()
	done := make(chan struct{})
	close(done)

	_, _, _, err := Exec{Done: done}.RunWithin(dir, time.Minute, []string{"touch", "ran"})

	if _, statErr := os.Stat(filepath.Join(dir, "ran")); !errors.Is(err, ErrCancelled) || statErr == nil {
		t.Errorf("got %v, ran: %v; want ErrCancelled, not run", err, statErr == nil)
	}
}
