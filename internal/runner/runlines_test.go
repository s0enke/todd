package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

// RunLines hands each whole stdout line to its caller, in order and without
// its line end (#1806). A last part without a line end is not handed over,
// and a command that writes nothing gives no line. Ran.Stdout stays nil.
func TestRunLinesHandsOverWholeLines(t *testing.T) {
	long := strings.Repeat("x", 200_000) // more than a pipe holds: it arrives in several reads
	for _, c := range []struct {
		name, script string
		want         []string
	}{
		{"in order", `printf 'a\nb\n\nc\n'`, []string{"a", "b", "", "c"}},
		{"a line in two writes", `printf 'a'; sleep 0.1; printf 'b\nc\n'`, []string{"ab", "c"}},
		{"a last part without its line end", `printf 'a\nb'`, []string{"a"}},
		{"nothing", "true", nil},
		{"a long line", "cat; echo; echo end", []string{long, "end"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got [][]byte
			ran, err := Exec{Stdin: []byte(long)}.RunLines(t.TempDir(), time.Minute, []string{"sh", "-c", c.script}, func(line []byte) { got = append(got, line) })

			var lines []string // read after the run: a line stays as it was handed over
			for _, l := range got {
				lines = append(lines, string(l))
			}
			if !slices.Equal(lines, c.want) {
				t.Errorf("%d lines %.80q, want %d lines %.80q", len(lines), lines, len(c.want), c.want)
			}
			if ran.Stdout != nil || ran.Exit != 0 || ran.TimedOut || err != nil {
				t.Errorf("stdout %.80q, exit %d, timed out %v, error %v; want none", ran.Stdout, ran.Exit, ran.TimedOut, err)
			}
		})
	}
}

// A line arrives while the process runs (#1806): the process here ends only
// once its first line was handed over.
func TestRunLinesHandsOverWhileTheProcessRuns(t *testing.T) {
	seen := filepath.Join(t.TempDir(), "seen")
	var got []string

	ran, err := Exec{}.RunLines(t.TempDir(), 30*time.Second, []string{"sh", "-c", `echo first; until [ -e "$1" ]; do sleep 0.01; done; echo second`, "sh", seen}, func(line []byte) {
		got = append(got, string(line))
		_ = os.WriteFile(seen, nil, 0o644)
	})

	if !slices.Equal(got, []string{"first", "second"}) || ran.TimedOut || err != nil {
		t.Errorf("lines %q, timed out %v, error %v; want first, second", got, ran.TimedOut, err)
	}
}

// A run cut at its limit has handed over its whole lines, those written after
// the SIGTERM too, and not its torn tail (#1806). It says which limit cut it.
func TestRunLinesCutKeepsTheWholeLines(t *testing.T) {
	ready := filepath.Join(t.TempDir(), "ready")
	e := Exec{After: afterHolderNoted(t, ready), Until: time.Now().Add(time.Minute)}
	var got []string

	ran, err := e.RunLines(t.TempDir(), time.Hour, []string{"sh", "-c", `trap 'printf "b\ntorn"; exit' TERM; echo a; : > "$1"; sleep 60 & wait`, "sh", ready}, func(line []byte) { got = append(got, string(line)) })

	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("lines %q, want a and b", got)
	}
	if !ran.TimedOut || !ran.AtDeadline || err != nil {
		t.Errorf("timed out %v, at the deadline %v, error %v; want timed out at the deadline", ran.TimedOut, ran.AtDeadline, err)
	}
}

// A command that fails gives its exit code and the tail of its stderr, and
// emits ToolStderrKept, as with RunLimited. With nothing but space on
// stdout it is an ErrTestCommand; a part without a line end is output (#1806).
func TestRunLinesFailed(t *testing.T) {
	for _, c := range []struct {
		name, print string
		exit        int
		err         error
	}{
		{"after a line", `printf 'a\n'`, 3, nil},
		{"after a line and space", `printf 'a\n'; sleep 0.1; printf '\n'`, 3, nil},
		{"after a part of a line", `printf a`, 3, nil},
		{"after space", `printf ' \n'`, 0, ErrTestCommand{3, "b | c | d"}},
		{"after nothing", "true", 0, ErrTestCommand{3, "b | c | d"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var heard domaineventtest.Memory

			ran, err := Exec{Events: &heard}.RunLines(t.TempDir(), time.Minute, []string{"sh", "-c", c.print + `; printf 'a\nb\nc\nd\n' >&2; exit 3`}, func([]byte) {})

			if ran.Exit != c.exit || ran.Stderr != "b | c | d" || ran.TimedOut || err != c.err {
				t.Errorf("exit %d, stderr %q, timed out %v, error %v; want exit %d, b | c | d, %v", ran.Exit, ran.Stderr, ran.TimedOut, err, c.exit, c.err)
			}
			if kept := eventsOf[domainevent.ToolStderrKept](&heard); len(kept) != 1 {
				t.Errorf("kept stderr %+v, want one", kept)
			}
		})
	}
}
