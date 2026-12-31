package check

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A tool run past the deadline is stopped, and the check ends with the
// deadline deny once the run is gone (#1775): the same deny as at the
// backstop. Real clock, kill grace 100 ms; the test's subshell ignores
// SIGTERM, so it dies by the SIGKILL. The deadline of 3 s leaves a loaded
// host time to start the test; the limit of 5 s stays below the backstop
// (3 s + 0.1 s + 1.1 s + 1 s), so Check returned through the stopped run.
func TestCheckStopsAToolRunAtTheDeadline(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2")})
	makeStart(t, git.Adapter{}, toy.Toy{}, root) // so the deny is the deadline's alone
	pidFile := filepath.Join(t.TempDir(), "pid")
	c := runner.ConfigFrom([]string{"TODD_DEADLINE=3s"})
	c.KillGrace = 100 * time.Millisecond
	test := ". ./calc.toy\ntest_add() {\n\ttrap '' TERM\n\techo $BASHPID > '" + pidFile + "'\n\tsleep 60\n}\n"

	start := time.Now()
	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", test)
	took := time.Since(start)

	want := "the check took longer than TODD_DEADLINE (3s): try the edit again, finished runs are kept; if it ends here again, tell the maintainer"
	if v.Verdict != "deny" || v.Cause != "todd-error" || v.Reason != want {
		t.Errorf("got %+v, want deny todd-error %q", v, want)
	}
	if took > 5*time.Second {
		t.Errorf("Check took %v, want the deadline plus the kill grace (about 3.1 s), below the backstop (5.2 s)", took)
	}
	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the test never ran: %v", err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if alive(pid) {
		t.Errorf("the test's process %d is still alive when Check returns", pid)
	}
}

// alive: pid runs; a zombie has ended (its state in /proc is Z).
func alive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	_, state, _ := strings.Cut(string(b), ") ")
	return err != nil || !strings.HasPrefix(state, "Z")
}
