package runner

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestPipeWriter is no test of its own: started by the test below with
// TODD_PIPE_WRITER set to a directory, it starts a copy of itself in a
// session of its own that holds its stdout and stderr, and exits once that
// copy noted its pid in the directory's "pid". The copy waits for a file
// "write", then writes to its stdout and notes in "result" whether the
// write failed with EPIPE.
func TestPipeWriter(t *testing.T) {
	dir := os.Getenv("TODD_PIPE_WRITER")
	if dir == "" {
		return
	}
	if os.Getenv("TODD_PIPE_WRITER_CHILD") != "" {
		pipeWriterChild(dir)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestPipeWriter$")
	child.Env = append(os.Environ(), "TODD_PIPE_WRITER_CHILD=1")
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	child.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // outside the run's group
	if child.Start() != nil {
		os.Exit(2)
	}
	if !appears(filepath.Join(dir, "pid")) {
		os.Exit(3)
	}
	os.Exit(0)
}

// pipeWriterChild is TestPipeWriter's copy.
func pipeWriterChild(dir string) {
	signal.Ignore(syscall.SIGPIPE) // a write to a closed pipe returns EPIPE
	_ = os.WriteFile(filepath.Join(dir, "pid"), []byte(strconv.Itoa(os.Getpid())), 0o644)
	result := "no write"
	if appears(filepath.Join(dir, "write")) {
		_, err := os.Stdout.Write([]byte("late\n"))
		result = strconv.FormatBool(errors.Is(err, syscall.EPIPE))
	}
	// whole or not there: the test reads it once it exists
	_ = os.WriteFile(filepath.Join(dir, "result.tmp"), []byte(result), 0o644)
	_ = os.Rename(filepath.Join(dir, "result.tmp"), filepath.Join(dir, "result"))
	os.Exit(0)
}

// appears says whether the file at path exists within 30 s.
func appears(path string) bool {
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

// A run stopped at its limit returns only once Wait is done (#940): a
// process outside its group that writes to the run's stdout after the
// return finds the pipe closed.
func TestRunWithinReturnsOnceThePipesClose(t *testing.T) {
	dir := t.TempDir()
	// A short wait (#996, #1714). The pipe grace stays well past the kill
	// grace: a run that returned at its SIGKILL would leave the pipe open.
	e := Exec{Env: []string{"TODD_PIPE_WRITER=" + dir}, After: afterHolderNoted(t, filepath.Join(dir, "pid")), KillGrace: 100 * time.Millisecond, PipeGrace: 500 * time.Millisecond}

	_, _, timedOut, _ := e.RunWithin(t.TempDir(), time.Minute, []string{os.Args[0], "-test.run=^TestPipeWriter$"})

	b, _ := os.ReadFile(filepath.Join(dir, "pid"))
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	t.Cleanup(func() {
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	if err := os.WriteFile(filepath.Join(dir, "write"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	appears(filepath.Join(dir, "result"))
	result, _ := os.ReadFile(filepath.Join(dir, "result"))
	if !timedOut || string(result) != "true" {
		t.Errorf("timed out %v, write failed with EPIPE: %q; want timed out, true", timedOut, result)
	}
}

// afterHolderNoted is a limit's timer that fires once the file at pidFile
// exists.
func afterHolderNoted(t *testing.T, pidFile string) func(time.Duration) <-chan time.Time {
	return func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time)
		go func() {
			for {
				if _, err := os.Stat(pidFile); err == nil {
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
