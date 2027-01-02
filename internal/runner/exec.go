package runner

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
)

// Exec is how todd runs a command (#158).
type Exec struct {
	ExecPrefix string   // put in front of every command todd runs; "" = host
	Env        []string // KEY=VALUE added to every command todd runs
	Metrics    string   // file each tool run appends a JSON line to (#75); "" = none
	Log        string   // a second such file; "" = none. Only tests set it: #1888 removes it
	// Until is the deadline from the start of the check; zero outside one.
	Until time.Time
	Stdin []byte // of the commands run with this config, e.g. a parse (#305)
	// After is the limit's timer, time.After if nil: a test fires it on an
	// event (#817). The kill grace stays on the real clock. check.Check
	// takes its backstop from it too (Q141), so a fake that fires for every
	// duration also ends the check.
	After func(time.Duration) <-chan time.Time
	// CheckID names the check each logged line belongs to (#802); "" outside
	// one.
	CheckID string
	// Route names the judging of changed tests over every package they ran
	// that each logged line is for (#1463); "" outside one.
	Route string
	// Done, once closed, stops the run in progress and every later one
	// (#934): the check's client is gone. Nil never closes.
	Done <-chan struct{}
	// KillGrace is how long a stopped run's group has between SIGTERM and
	// SIGKILL; zero is killGrace (#996: a test sets ms).
	KillGrace time.Duration
	// PipeGrace is how long Wait keeps a run's pipes open once its process
	// exited; zero is a second past the kill grace (#1714: a test sets ms).
	PipeGrace time.Duration
	// Events hears each domain event that Emit gets; nil = no listener.
	Events domainevent.Listener
}

// Graces gives a run's kill grace and how long Wait keeps its pipes open
// once its process exited (#940): a second past the kill grace unless
// PipeGrace is set, so a stopped run's group gets its SIGKILL before the
// pipes close. Pinned by TestRunWithinKillsTheGroupBeforeThePipesClose and
// TestGraces.
func (c Exec) Graces() (kill, pipe time.Duration) {
	kill, pipe = c.KillGrace, c.PipeGrace
	if kill == 0 {
		kill = killGrace
	}
	if pipe == 0 {
		pipe = kill + time.Second
	}
	return kill, pipe
}

// Run runs a test command like runWithin, the watchdog grace on top of
// timeout: the test runner stops itself at timeout.
func (c Exec) Run(dir string, timeout time.Duration, argv []string) (stdout []byte, exit int, timedOut bool, err error) {
	return c.RunWithin(dir, timeout+watchdogGrace, argv)
}

// RunTests is Run, saying as RunLimited does which limit stopped a run that
// timed out (#1829).
func (c Exec) RunTests(dir string, timeout time.Duration, argv []string) (Ran, error) {
	return c.RunLimited(dir, timeout+watchdogGrace, argv)
}

// Ran is what a run of RunLimited or RunLines gave.
type Ran struct {
	Stdout     []byte // nil from RunLines
	Stderr     string // the tail, of a command that failed after printing
	Exit       int
	TimedOut   bool // killed at its own limit or the check's deadline
	AtDeadline bool // the check's deadline came before its own limit: with TimedOut, it stopped the run (#1742)
}

// RunLimited is RunWithin with the tail of stderr of a command that failed
// after printing (#948), and which limit stopped a run that timed out
// (#1742). A command that failed logs the last 50 lines of its stderr as a
// "tool stderr" line (#940): display only.
func (c Exec) RunLimited(dir string, limit time.Duration, argv []string) (Ran, error) {
	var all string
	var ran Ran
	var err error
	ran.Stdout, ran.Exit, ran.TimedOut, err = c.runWithin(dir, limit, argv, &all, &ran.AtDeadline)
	ran.Stderr = c.logStderr(argv, all)
	return ran, err
}

// logStderr logs the last 50 lines of the stderr of a command that failed,
// if there are any, and returns its tail.
func (c Exec) logStderr(argv []string, all string) string {
	if all != "" {
		c.Emit(domainevent.ToolStderrKept{Argv: argv, Stderr: lastLines(all, 50)})
	}
	return tail(all, 3)
}

// RunLines is RunLimited, handing each whole line of stdout to line while
// the command runs (#1806): in order, without its line end, for the callee
// to keep. Ran.Stdout is always nil. A run that was stopped has handed over
// each whole line that arrived. A last part without its line end is never
// handed over. line runs on another goroutine, never after the return; the
// run waits for it, also past its limit, so it must not block. Lines it has
// not read by the end of the pipe grace are lost, unseen after a cut.
func (c Exec) RunLines(dir string, limit time.Duration, argv []string, line func([]byte)) (Ran, error) {
	shell, cmd := c.command(argv, dir)
	out := &lineWriter{line: line}
	cmd.Stdout = out
	var all string
	var ran Ran
	var err error
	ran.Exit, ran.TimedOut, err = c.run(shell, cmd, limit, argv, &all, &ran.AtDeadline)
	ran.Stderr = c.logStderr(argv, all)
	if err == nil {
		ran.Exit, err = result(ran.Exit, out.printed || len(bytes.TrimSpace(out.rest)) != 0, all)
	}
	return ran, err
}

// lineWriter hands each whole line written to it to line.
type lineWriter struct {
	line    func([]byte)
	rest    []byte // of a line whose end is still to come
	printed bool   // a whole line held something other than space
}

func (w *lineWriter) Write(p []byte) (int, error) {
	for part := range bytes.SplitAfterSeq(p, []byte("\n")) {
		w.rest = append(w.rest, part...)
		if line, whole := bytes.CutSuffix(w.rest, []byte("\n")); whole {
			w.printed = w.printed || len(bytes.TrimSpace(line)) != 0
			w.line(line)
			w.rest = nil // the line is the callee's now
		}
	}
	return len(p), nil
}

// RunWithin runs argv behind the exec prefix from dir and returns its
// stdout and exit code. timedOut: killed after limit.
func (c Exec) RunWithin(dir string, limit time.Duration, argv []string) (stdout []byte, exit int, timedOut bool, err error) {
	return c.runWithin(dir, limit, argv, new(string), new(bool))
}

// runWithin is RunWithin, putting the stderr of a command that failed in
// *failedStderr, and in *atDeadline whether the check's deadline comes
// before limit: the one that stops a run that times out (#1742).
func (c Exec) runWithin(dir string, limit time.Duration, argv []string, failedStderr *string, atDeadline *bool) (stdout []byte, exit int, timedOut bool, err error) {
	line, cmd := c.command(argv, dir)
	var out bytes.Buffer
	cmd.Stdout = &out
	exit, timedOut, err = c.run(line, cmd, limit, argv, failedStderr, atDeadline)
	if timedOut || err != nil {
		return nil, exit, timedOut, err
	}
	exit, err = result(exit, len(bytes.TrimSpace(out.Bytes())) != 0, *failedStderr)
	if err != nil {
		return nil, exit, false, err
	}
	return out.Bytes(), exit, false, nil
}

// result is the exit code of a run that ended by itself, or an
// ErrTestCommand if it failed and printed nothing but space.
func result(exit int, printed bool, stderr string) (int, error) {
	if exit != 0 && !printed {
		return 0, ErrTestCommand{exit, tail(stderr, 3)}
	}
	return exit, nil
}

// run is the part of a run that the entry points share: it starts cmd, which
// command made with line and whose stdout the caller has set, waits for it
// and logs it. failedStderr and atDeadline are those of runWithin.
func (c Exec) run(line string, cmd *exec.Cmd, limit time.Duration, argv []string, failedStderr *string, atDeadline *bool) (exit int, timedOut bool, err error) {
	if !c.Until.IsZero() {
		own := limit
		limit = min(limit, time.Until(c.Until)) // the check's deadline (#82)
		*atDeadline = limit != own
	}
	start := time.Now()
	defer func() {
		code := exit
		if err != nil {
			code = -1 // never started or never waited for: no exit code
		}
		c.logRun(argv, time.Since(start), code, timedOut)
	}()
	select {
	case <-c.Done:
		return exit, false, ErrCancelled // exit: none
	default:
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	// Once the run's processes are gone, a process outside its group may
	// still hold its stdout or stderr: Wait closes them after the pipe grace
	// (#940). Wait's ErrWaitDelay is a problem, never a pass, even after
	// exit 0: output after the delay is lost.
	kill, pipe := c.Graces()
	cmd.WaitDelay = pipe
	// The run's fd 3: todd holds its write end until the run is done, so
	// the run's group dies with todd, however todd ends (#934).
	hold, err := startHeld(cmd)
	defer func() { _ = hold.Close() }()
	if err != nil {
		return 0, false, fmt.Errorf("%s: %w", line, err)
	}
	timedOut, err = c.wait(cmd, kill, limit)
	if timedOut || err == ErrCancelled {
		return 0, timedOut, err // exit: none
	}
	var failed *exec.ExitError
	if err != nil && !errors.As(err, &failed) {
		return 0, false, fmt.Errorf("%s: %w", line, err)
	}
	if failed == nil {
		return 0, false, nil
	}
	*failedStderr = stderr.String()
	return failed.ExitCode(), false, nil
}

// wait returns once cmd and its output are done: err is that of cmd.Wait,
// nil for a run it stopped at limit, ErrCancelled for one it stopped as
// c.Done closed. A stopped group gets SIGTERM, and SIGKILL if cmd.Wait has
// not returned within kill.
func (c Exec) wait(cmd *exec.Cmd, kill, limit time.Duration) (timedOut bool, err error) {
	done := make(chan struct{})
	go func() { err = cmd.Wait(); close(done) }()
	after := time.After
	if c.After != nil {
		after = c.After
	}
	stop := func() { // SIGTERM to the group, SIGKILL after the grace
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(kill):
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			<-done
		}
	}
	select {
	case <-done:
	case <-after(limit):
		stop()
		timedOut, err = true, nil
	case <-c.Done:
		stop()
		err = ErrCancelled
	}
	return timedOut, err
}

// startHeld starts cmd with the read end of a new pipe as its fd 3 and
// returns the write end, which the caller closes once the run is done.
func startHeld(cmd *exec.Cmd) (*os.File, error) {
	held, hold, err := os.Pipe()
	cmd.ExtraFiles = []*os.File{held}
	if err == nil {
		err = cmd.Start()
	}
	_ = held.Close()
	return hold, err
}

// command is the command that runs argv behind the exec prefix from dir, and
// its shell line for an error text. Where its output goes is the caller's.
func (c Exec) command(argv []string, dir string) (string, *exec.Cmd) {
	line := strings.TrimSpace(c.ExecPrefix + " " + shellQuote(argv))
	cmd := exec.Command("/bin/sh", "-c", groupWatch+line)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(c.Stdin)
	// Never the caller's coverage dir: todd may itself run under coverage (#171).
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "GOCOVERDIR=") }), c.Env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // own group: kill all children
	return line, cmd
}

// logRun appends one JSON line for a tool run to the metrics file (#75).
// A write failure is ignored: metrics never change a verdict. A failed
// open leaves f nil, and a nil *os.File only returns os.ErrInvalid.
func (c Exec) logRun(argv []string, took time.Duration, exit int, timedOut bool) {
	c.Emit(domainevent.ToolRan{Argv: argv, Took: took, Exit: exit, TimedOut: timedOut})
}

// LogLine appends one JSON line with msg and the key/value args to the
// metrics file and the log file, if there are any: an empty path opens no
// file, and writes to none (#615).
//
// Deprecated: use Emit with a typed event of package domainevent. For a new
// kind of line, add an event type there and a case to logfile.EventLine (#1805).
func (c Exec) LogLine(msg string, args ...any) {
	if c.CheckID != "" {
		args = append(slices.Clip(args), "check_id", c.CheckID)
	}
	if c.Route != "" {
		args = append(slices.Clip(args), "route", c.Route)
	}
	for _, path := range []string{c.Metrics, c.Log} {
		f, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		slog.New(slog.NewJSONHandler(f, nil)).Info(msg, args...)
		_ = f.Close()
	}
}

// ErrCancelled: the run was stopped, or never started, as its Done closed
// (#934).
var ErrCancelled = errors.New("the check was cancelled: its client is gone")

// ErrTestCommand: the test command exited non-zero and printed nothing on
// stdout, so no tests ran (e.g. Docker unreachable). For a coverage run, whose
// command exits 0 also if a test fails, whatever it printed (#2065).
type ErrTestCommand struct {
	Exit   int
	Stderr string
}

func (e ErrTestCommand) Error() string {
	return fmt.Sprintf("test command failed (exit %d): %s", e.Exit, e.Stderr)
}

// Watchdog: todd kills a command this long after its timeout, so a hang
// outside the test runner never reaches the hook timeout.
const watchdogGrace = 10 * time.Second

const killGrace = 3 * time.Second // SIGTERM, then SIGKILL

// groupWatch starts each run with a watcher in its group: once fd 3 ends,
// as todd closes it after the run or dies, it kills the group, itself
// included (#934). It holds none of the run's output, and uses only sh's
// builtins: a run may have no PATH. The group is the one the run's sh
// leads ($$ is that sh's pid in the subshell too), not the watcher's own:
// a run that only joined another group, as without Setpgid, kills nothing
// of it (#950).
const groupWatch = "{ read -r _ <&3; kill -KILL -$$; } >/dev/null 2>&1 </dev/null & "

// shellQuote joins argv for sh, single-quoting every word.
func shellQuote(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(q, " ")
}

// tail returns the last n non-empty lines of s, joined by " | ".
func tail(s string, n int) string {
	return strings.Join(lastLines(s, n), " | ")
}

// lastLines returns the last n lines of s, without its leading and
// trailing space.
func lastLines(s string, n int) []string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[max(0, len(lines)-n):]
}
