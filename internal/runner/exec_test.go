package runner

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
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

// Past the limit, or the check's deadline (Until) if that comes first, the
// command's whole process group gets SIGTERM: timedOut, no stdout.
func TestRunWithinTimesOut(t *testing.T) {
	for name, c := range map[string]struct {
		e     Exec
		limit time.Duration
	}{
		"the limit":    {Exec{}, 200 * time.Millisecond},
		"the deadline": {Exec{Until: time.Now().Add(200 * time.Millisecond)}, 10 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var fired time.Time // when the limit's timer started: after the process did (#817)
			e := c.e
			e.After = func(d time.Duration) <-chan time.Time { fired = time.Now(); return time.After(d) }

			out, exit, timedOut, err := e.RunWithin(t.TempDir(), c.limit, []string{"sh", "-c", "sleep 5 & wait"})

			if took := time.Since(fired); !timedOut || out != nil || exit != 0 || err != nil || took > 2*time.Second {
				t.Errorf("got %q, exit %d, timed out %v, error %v after %v; want timed out within 2s", out, exit, timedOut, err, took)
			}
		})
	}
}

// A command that ignores SIGTERM gets SIGKILL 3s later. The limit fires
// once the command has set its trap (#817): SIGTERM never comes first.
func TestRunWithinKillsAfterGrace(t *testing.T) {
	t.Parallel()
	ready := filepath.Join(t.TempDir(), "ready")
	var fired time.Time
	e := Exec{After: func(time.Duration) <-chan time.Time {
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

	if took := time.Since(fired); !timedOut || took < 2500*time.Millisecond || took > 10*time.Second {
		t.Errorf("timed out %v after %v, want killed after 0.1s + 3s", timedOut, took)
	}
}

// Run stops the command 10s after timeout, the test runner's own timeout.
func TestRun(t *testing.T) {
	out, exit, timedOut, err := Exec{}.Run(t.TempDir(), 0, []string{"sh", "-c", "sleep 0.2; echo hi"})
	if string(out) != "hi\n" || exit != 0 || timedOut || err != nil {
		t.Errorf("got %q, exit %d, timed out %v, error %v; want hi within the 10s grace", out, exit, timedOut, err)
	}
}

// records are the JSON lines in path.
func records(t *testing.T, path string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var recs []map[string]any
	for d := json.NewDecoder(f); d.More(); {
		var r map[string]any
		if err := d.Decode(&r); err != nil {
			t.Fatal(err)
		}
		recs = append(recs, r)
	}
	return recs
}

// Each run appends a "tool run" line to the metrics and the log file: the
// command, its exit code (that of an ErrTestCommand too, -1 for a command
// that never started), whether it timed out, and its time in ms.
func TestRunWithinLogsRun(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		name     string
		dir      string
		script   string
		exit     float64
		timedOut bool
	}{
		{"pass", dir, "true", 0, false},
		{"fail without stdout", dir, "exit 3", 3, false},
		{"never starts", filepath.Join(dir, "gone"), "true", -1, false},
		{"timeout", dir, "sleep 5", 0, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := Exec{Metrics: filepath.Join(t.TempDir(), "metrics.jsonl"), Log: filepath.Join(t.TempDir(), "log.jsonl")}
			e.After = func(time.Duration) <-chan time.Time { // the limit fires only for the timeout row (#829)
				if !c.timedOut {
					return nil // never: a slow start is no timeout
				}
				fired := make(chan time.Time)
				close(fired)
				return fired
			}

			_, _, _, _ = e.RunWithin(c.dir, 200*time.Millisecond, []string{"sh", "-c", c.script})

			for _, path := range []string{e.Metrics, e.Log} {
				recs := records(t, path)
				if len(recs) != 1 {
					t.Fatalf("%s: %d lines, want 1", path, len(recs))
				}
				r := recs[0]
				argv, _ := r["argv"].([]any)
				if r["msg"] != "tool run" || len(argv) != 3 || argv[2] != c.script || r["exit"] != c.exit || r["timed_out"] != c.timedOut || r["ms"] == nil {
					t.Errorf("%s: %v, want tool run %q, exit %v, timed out %v, ms", path, r, c.script, c.exit, c.timedOut)
				}
			}
		})
	}
}

// LogLine writes to each file it has, a new one with mode 0644 (before the
// umask); without a metrics file the log file still gets the line.
func TestLogLine(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log.jsonl")

	Exec{Log: log}.LogLine("check", "file", "a.go")

	if recs := records(t, log); len(recs) != 1 || recs[0]["msg"] != "check" || recs[0]["file"] != "a.go" {
		t.Errorf("log %v, want one check line for a.go", recs)
	}
	_, wantFile := made(t)
	if f, err := os.Stat(log); err != nil || f.Mode() != wantFile {
		t.Errorf("log: %v, want mode %v", err, wantFile)
	}
}
