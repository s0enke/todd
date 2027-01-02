package runner

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

// RunWithin returns the command's stdout and exit code. A failed command
// that printed nothing on stdout ran no tests: an ErrTestCommand with its
// exit code and the last 3 lines of its stderr.
func TestRunWithinResult(t *testing.T) {
	for _, c := range []struct {
		name, script string
		stdout       string
		exit         int
		err          error
	}{
		{"pass", "echo hi", "hi\n", 0, nil},
		{"fail with stdout", "echo hi; exit 3", "hi\n", 3, nil},
		{"fail without stdout", "for l in a b c d; do echo $l >&2; done; exit 3", "", 0, ErrTestCommand{3, "b | c | d"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, exit, timedOut, err := Exec{}.RunWithin(t.TempDir(), 10*time.Second, []string{"sh", "-c", c.script})

			if string(out) != c.stdout || exit != c.exit || timedOut || err != c.err {
				t.Errorf("got %q, exit %d, timed out %v, error %v; want %q, exit %d, %v", out, exit, timedOut, err, c.stdout, c.exit, c.err)
			}
		})
	}
}

func TestErrTestCommand(t *testing.T) {
	if got, want := (ErrTestCommand{3, "b | c"}).Error(), "test command failed (exit 3): b | c"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The command runs behind the exec prefix, from dir, with Env added to the
// process env, Stdin on its stdin and each word of argv quoted. The caller's
// GOCOVERDIR is never passed on (#171).
func TestRunWithinCommand(t *testing.T) {
	t.Setenv("GOCOVERDIR", "/cover")
	dir := t.TempDir()
	e := Exec{ExecPrefix: "env X=1", Env: []string{"Y=2"}, Stdin: []byte("in")}

	out, _, _, err := e.RunWithin(dir, 10*time.Second, []string{"sh", "-c", `echo "$X $Y $(cat) ${GOCOVERDIR-none} $1 $(pwd -P)"`, "sh", "it's"})

	real, _ := filepath.EvalSymlinks(dir)
	if want := "1 2 in none it's " + real + "\n"; err != nil || string(out) != want {
		t.Errorf("got %q (%v), want %q", out, err, want)
	}
}

// A command that does not start returns an error and exit 0.
func TestRunWithinNeverStarts(t *testing.T) {
	out, exit, timedOut, err := Exec{}.RunWithin(filepath.Join(t.TempDir(), "gone"), 10*time.Second, []string{"true"})

	if err == nil || exit != 0 || timedOut || out != nil {
		t.Errorf("got %q, exit %d, timed out %v, error %v; want an error, exit 0", out, exit, timedOut, err)
	}
}

// A command that ignores SIGTERM gets SIGKILL its kill grace later (#996:
// 100 ms here). The limit fires once the command has set its trap (#817):
// SIGTERM never comes first.
func TestRunWithinKillsAfterGrace(t *testing.T) {
	t.Parallel()
	ready := filepath.Join(t.TempDir(), "ready")
	var fired time.Time
	e := Exec{KillGrace: 100 * time.Millisecond, After: func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time)
		go func() {
			for {
				if _, err := os.Stat(ready); err == nil {
					fired = time.Now()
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
	}}

	_, _, timedOut, _ := e.RunWithin(t.TempDir(), 100*time.Millisecond, []string{"sh", "-c", "trap '' TERM; : > \"$1\"; sleep 20", "sh", ready})

	if took := time.Since(fired); !timedOut || took < 80*time.Millisecond || took > 10*time.Second {
		t.Errorf("timed out %v after %v, want killed after the 100 ms grace", timedOut, took)
	}
}

// Run stops the command 10s after timeout, the test runner's own timeout.
func TestRun(t *testing.T) {
	out, exit, timedOut, err := Exec{}.Run(t.TempDir(), 0, []string{"sh", "-c", "sleep 0.2; echo hi"})
	if string(out) != "hi\n" || exit != 0 || timedOut || err != nil {
		t.Errorf("got %q, exit %d, timed out %v, error %v; want hi within the 10s grace", out, exit, timedOut, err)
	}
}

// Each run is one event: the command, its exit code (that of an
// ErrTestCommand too, -1 for a command that never started), whether it timed
// out, and its time.
func TestRunWithinLogsRun(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		name     string
		dir      string
		script   string
		exit     int
		timedOut bool
	}{
		{"pass", dir, "true", 0, false},
		{"fail without stdout", dir, "exit 3", 3, false},
		{"never starts", filepath.Join(dir, "gone"), "true", -1, false},
		{"timeout", dir, "sleep 5", 0, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var heard domaineventtest.Memory
			e := Exec{Events: &heard}
			e.After = func(time.Duration) <-chan time.Time { // the limit fires only for the timeout row (#829)
				if !c.timedOut {
					return nil // never: a slow start is no timeout
				}
				fired := make(chan time.Time)
				close(fired)
				return fired
			}

			_, _, _, _ = e.RunWithin(c.dir, 200*time.Millisecond, []string{"sh", "-c", c.script})

			events := heard.Events()
			if len(events) != 1 {
				t.Fatalf("heard %v, want one event", events)
			}
			ran, _ := events[0].(domainevent.ToolRan)
			took := ran.Took
			ran.Took = 0 // another one in each run
			want := domainevent.ToolRan{Argv: []string{"sh", "-c", c.script}, Exit: c.exit, TimedOut: c.timedOut}
			if !reflect.DeepEqual(ran, want) || took <= 0 {
				t.Errorf("heard %+v, took %v, want %+v and a time", ran, took, want)
			}
		})
	}
}
