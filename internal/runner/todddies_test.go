package runner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestFakeTodd is no test of its own: started by the tests below with
// TODD_FAKE_TODD set, it is a todd whose one tool run is that line.
func TestFakeTodd(t *testing.T) {
	line := os.Getenv("TODD_FAKE_TODD")
	if line == "" {
		return
	}
	_, _, _, _ = Exec{}.RunWithin(t.TempDir(), time.Minute, []string{"sh", "-c", line})
	os.Exit(0)
}

// startFakeTodd starts a fake todd whose tool run notes its pid and
// sleeps, and returns the fake todd and the sleep's pid once it sleeps.
func startFakeTodd(t *testing.T) (*exec.Cmd, int) {
	t.Helper()
	pidFile := filepath.Join(t.TempDir(), "pid")
	cmd := exec.Command(os.Args[0], "-test.run=^TestFakeTodd$")
	cmd.Env = append(os.Environ(), "TODD_FAKE_TODD=echo $$ > '"+pidFile+"'; exec sleep 60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(waited) }()
	var pid int
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-waited
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	for end := time.Now().Add(30 * time.Second); pid == 0; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the fake todd's run did not start within 30 s")
		}
		b, _ := os.ReadFile(pidFile) // not there yet: no pid
		pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	return cmd, pid
}

// running: pid is alive, not a zombie (in a container nothing may reap an
// orphan).
func running(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	_, state, _ := strings.Cut(string(b), ") ")
	return err != nil || !strings.HasPrefix(state, "Z")
}

// gone waits up to limit for pid to stop running.
func gone(pid int, limit time.Duration) bool {
	for end := time.Now().Add(limit); running(pid); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
	}
	return true
}

// A tool run dies with its todd, even one killed with SIGKILL, which can
// clean up nothing itself (#934); another todd's run lives on.
func TestRunDiesWithTodd(t *testing.T) {
	killed, dies := startFakeTodd(t)
	_, other := startFakeTodd(t)

	_ = killed.Process.Signal(syscall.SIGKILL)

	if !gone(dies, 5*time.Second) {
		t.Fatalf("the run of the killed todd (pid %d) is alive 5 s later", dies)
	}
	if !running(other) {
		t.Errorf("the other todd's run (pid %d) died too", other)
	}
}

// A run that ends returns at once with its output: nothing it leaves
// behind holds its stdout (#934).
func TestRunReturnsAtItsEnd(t *testing.T) {
	start := time.Now()

	out, exit, timedOut, err := Exec{}.RunWithin(t.TempDir(), time.Minute, []string{"echo", "hi"})

	if string(out) != "hi\n" || exit != 0 || timedOut || err != nil || time.Since(start) > 2*time.Second {
		t.Errorf("got %q, exit %d, timed out %v, %v after %v; want hi at once", out, exit, timedOut, err, time.Since(start))
	}
}

// What a run leaves running in its group dies when the run ends (#934):
// its group is todd's to clean up.
func TestRunEndKillsWhatItLeft(t *testing.T) {
	out, _, _, err := Exec{}.RunWithin(t.TempDir(), time.Minute, []string{"sh", "-c", "sleep 60 >/dev/null 2>&1 & echo $!"})
	pid, convErr := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || convErr != nil {
		t.Fatalf("got %q, %v", out, err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })

	if !gone(pid, 2*time.Second) {
		t.Errorf("the run's background sleep (pid %d) is alive 2 s after the run", pid)
	}
}

// A run leaves no file of todd's open (#934).
func TestRunLeavesNoOpenFile(t *testing.T) {
	before, err := os.ReadDir("/dev/fd")
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, _ = Exec{}.RunWithin(t.TempDir(), time.Minute, []string{"true"})

	if after, err := os.ReadDir("/dev/fd"); err != nil || len(after) != len(before) {
		t.Errorf("%d open files after the run, %d before (%v)", len(after), len(before), err)
	}
}
