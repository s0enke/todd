package golang

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// fakeGo runs the script of argv with a fake go and nproc on PATH: go list
// names example.com/root, go test runs the fake's body for its -run pattern
// ($run), with $SYNC a directory the calls share. nproc prints cpus.
func fakeGo(t *testing.T, argv []string, cpus, body string) (string, error) {
	t.Helper()
	bin, sync := t.TempDir(), t.TempDir()
	for name, src := range map[string]string{
		"go": "#!/bin/sh\n[ \"$1\" = list ] && { echo example.com/root; exit 0; }\n" +
			"while [ $# -gt 0 ]; do [ \"$1\" = -run ] && run=$2; shift; done\n" + body,
		"nproc": "#!/bin/sh\necho " + cpus + "\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(src), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "SYNC="+sync)
	out, err := cmd.Output()
	return string(out), err
}

// The go test calls of a units command run side by side (#458): the first
// call waits until the second has started. Their output still comes in the
// calls' order, though the second finishes first.
func TestUnitsCommandCallsOverlapInOrder(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/p", Test: "TestA"},
		{Package: "example.com/p", Test: "TestB/x"},
	})

	out, err := fakeGo(t, argv, "4", `case "$run" in
'^(TestA)$') i=0; while [ ! -e "$SYNC/b" ] && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done
  [ -e "$SYNC/b" ] || exit 7; echo A;;
*) touch "$SYNC/b"; echo B;;
esac
`)

	if err != nil || out != "A\nB\n" {
		t.Errorf("got %q, %v; want \"A\\nB\\n\" and exit 0: the first call sees the second start", out, err)
	}
}

// Each call's stderr comes in the calls' order too, though the second call
// writes first (#458): lines of parallel calls do not interleave.
func TestUnitsCommandStderrInOrder(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/p", Test: "TestA"},
		{Package: "example.com/p", Test: "TestB/x"},
	})

	_, err := fakeGo(t, argv, "4", `case "$run" in
'^(TestA)$') i=0; while [ ! -e "$SYNC/b" ] && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; echo A >&2;;
*) echo B >&2; touch "$SYNC/b";;
esac
exit 1
`)

	var failed *exec.ExitError
	if !errors.As(err, &failed) || string(failed.Stderr) != "A\nB\n" {
		t.Errorf("got %v, want a non-zero exit with stderr \"A\\nB\\n\"", err)
	}
}

// One failing call of three makes the run exit non-zero (#458), and the
// other calls' output still comes.
func TestUnitsCommandOneCallFails(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/p", Test: "TestA"},
		{Package: "example.com/p", Test: "TestB/x"},
		{Package: "example.com/p", Test: "TestC/y"},
	})

	out, err := fakeGo(t, argv, "4", `echo "$run"; case "$run" in *TestB*) exit 1;; esac
`)

	if want := "^(TestA)$\n^(TestB)$/^(x)$\n^(TestC)$/^(y)$\n"; err == nil || out != want {
		t.Errorf("got %q, %v; want %q and a non-zero exit", out, err, want)
	}
}

// A pattern reaches go unchanged (#458): xargs gets only the calls'
// indexes, so a quote in a data set's name is no quote to it.
func TestUnitsCommandPatternUnchanged(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/p", Test: "TestQ/it's"},
	})

	out, err := fakeGo(t, argv, "4", `printf '%s\n' "$run"
`)

	if want := "^(TestQ)$/^(it's)$\n"; err != nil || out != want {
		t.Errorf("got %q, %v; want %q", out, err, want)
	}
}

// At most nproc calls run at once (#458): with one CPU, no two overlap.
func TestUnitsCommandAtMostNproc(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/p", Test: "TestA"},
		{Package: "example.com/p", Test: "TestB/x"},
	})

	_, err := fakeGo(t, argv, "1", `mkdir "$SYNC/lock" || exit 9; sleep 0.3; rmdir "$SYNC/lock"
`)

	if err != nil {
		t.Errorf("got %v, want exit 0: two calls overlapped", err)
	}
}

// The root package's calls run one after another, though CPUs are free
// (#301, #458): go list names the root package of the working dir.
func TestUnitsCommandRootCallsInTurn(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/root", Test: "TestA"},
		{Package: "example.com/root", Test: "TestB/x"},
	})

	_, err := fakeGo(t, argv, "4", `mkdir "$SYNC/lock" || exit 9; sleep 0.3; rmdir "$SYNC/lock"
`)

	if err != nil {
		t.Errorf("got %v, want exit 0: two root calls overlapped", err)
	}
}

// A call that dies by a signal stops xargs before the later calls start
// (#458): the run still exits non-zero, and the calls never started print
// nothing rather than a missing file.
func TestUnitsCommandEarlyStop(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/p", Test: "TestA"},
		{Package: "example.com/p", Test: "TestB/x"},
		{Package: "example.com/p", Test: "TestC/y"},
	})

	_, err := fakeGo(t, argv, "1", `[ "$run" = '^(TestA)$' ] && kill -9 $PPID
echo ok
`)

	var failed *exec.ExitError
	if !errors.As(err, &failed) {
		t.Fatalf("got %v, want a non-zero exit", err)
	}
	if strings.Contains(string(failed.Stderr), "No such file") {
		t.Errorf("stderr %q, want no missing output file", failed.Stderr)
	}
}
