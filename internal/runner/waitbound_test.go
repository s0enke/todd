package runner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestPipeHolder is no test of its own: started by the test below with
// TODD_PIPE_HOLDER set to a file, it starts a copy of itself in a session
// of its own that holds its stdout and stderr, notes that copy's pid in the
// file once it runs, and exits.
func TestPipeHolder(t *testing.T) {
	pidFile := os.Getenv("TODD_PIPE_HOLDER")
	if pidFile == "" {
		return
	}
	if os.Getenv("TODD_PIPE_HOLDER_CHILD") != "" {
		_ = os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0o644)
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestPipeHolder$")
	child.Env = append(os.Environ(), "TODD_PIPE_HOLDER_CHILD=1")
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	child.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // outside the run's group
	if child.Start() != nil {
		os.Exit(2)
	}
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if b, _ := os.ReadFile(pidFile); len(b) > 0 {
			os.Exit(0)
		}
	}
	os.Exit(3)
}

// afterHolderStarts is a limit's timer that fires once the holder noted its
// pid in pidFile.
func afterHolderStarts(t *testing.T, pidFile string) func(time.Duration) <-chan time.Time {
	return func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time)
		go func() {
			for {
				if b, _ := os.ReadFile(pidFile); len(b) > 0 {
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
}

// A run returns while a process outside its group still holds its stdout
// and stderr (#940): once the run's own processes are gone, Wait gives up on
// the pipes after the pipe grace (Graces; both graces are short here, #996,
// #1714). A run that ends at its limit is timed out; one that exits 0 is a
// problem, never a pass, as output after the delay is lost.
func TestRunWithinReturnsPastAHeldPipe(t *testing.T) {
	for name, fired := range map[string]bool{"the limit fired": true, "the run exits": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pidFile := filepath.Join(t.TempDir(), "pid")
			// The pipe grace leaves the limit's timer time to see the pid first.
			e := Exec{Env: []string{"TODD_PIPE_HOLDER=" + pidFile}, KillGrace: 100 * time.Millisecond, PipeGrace: 500 * time.Millisecond}
			if fired {
				e.After = afterHolderStarts(t, pidFile)
			}

			_, _, timedOut, err := e.RunWithin(t.TempDir(), time.Minute, []string{os.Args[0], "-test.run=^TestPipeHolder$"})

			b, _ := os.ReadFile(pidFile)
			pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
			t.Cleanup(func() {
				if pid > 0 {
					_ = syscall.Kill(pid, syscall.SIGKILL)
				}
			})
			if pid == 0 || !running(pid) {
				t.Errorf("the holder (pid %d) is gone: the run waited for it", pid)
			}
			if fired && !timedOut {
				t.Errorf("timed out %v, err %v; want timed out", timedOut, err)
			}
			if !fired && !errors.Is(err, exec.ErrWaitDelay) {
				t.Errorf("err %v; want a problem naming exec.ErrWaitDelay", err)
			}
		})
	}
}
