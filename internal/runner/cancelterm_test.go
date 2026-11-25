package runner

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A cancelled run gets SIGTERM before the SIGKILL, so it can clean up, as
// a remote exec prefix's trap does (#934).
func TestRunCancelTermsFirst(t *testing.T) {
	tmp := t.TempDir()
	pidFile, termed := filepath.Join(tmp, "pid"), filepath.Join(tmp, "termed")
	done := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		_, _, _, _ = Exec{Done: done}.RunWithin(tmp, time.Minute, []string{"sh", "-c", "trap 'echo > \"" + termed + "\"; exit' TERM; echo $$ > '" + pidFile + "'; sleep 60 & wait"})
		close(returned)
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
	<-returned

	if _, err := os.Stat(termed); err != nil {
		t.Errorf("the run's TERM trap did not run: %v", err)
	}
}
