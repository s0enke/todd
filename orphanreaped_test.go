package todd_test

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Process 1 of the container the suite runs in reaps an orphan that ended
// (#1853). Each run of the runner leaves one, its groupWatch. Not reaped, it
// holds a process id until the container ends: a wide pass-one run filled the
// Docker VM's in 13 minutes, and no container started any more. A signal 0
// still reaches an ended process that is not reaped.
func TestContainerReapsOrphans(t *testing.T) {
	t.Parallel()
	out, err := exec.Command("sh", "-c", "true >/dev/null & echo $!").Output()
	if err != nil {
		t.Fatal(err)
	}
	orphan, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(10 * time.Second); syscall.Kill(orphan, 0) == nil; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the ended orphan %d still holds its process id after 10 s: process 1 does not reap (init: true in compose.yaml)", orphan)
		}
	}
}
