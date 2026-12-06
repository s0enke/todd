package golang

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// wrapperGo is a fake go first on PATH, in a project with package calc:
// `go test -c -o OUT` writes OUT, a test binary running $FAKE_TESTS, or
// fails with FAKE_BUILD=fail; `go run` writes its args to $FAKE_RUN. It
// gives the project root and that file.
func wrapperGo(t *testing.T) (root, ran string) {
	t.Helper()
	bin, root := t.TempDir(), t.TempDir()
	fake := `#!/bin/sh
case $1 in
test)
	[ "$FAKE_BUILD" = fail ] && exit 1
	for a; do [ "$prev" = -o ] && out=$a; prev=$a; done
	printf '#!/bin/sh\n%s\n' "$FAKE_TESTS" > "$out" && chmod +x "$out" ;;
run)
	shift; printf '%s\n' "$@" > "$FAKE_RUN" ;;
esac
`
	for path, src := range map[string]string{
		filepath.Join(bin, "go"):            fake,
		filepath.Join(root, "calc/calc.go"): "package calc\n",
		filepath.Join(root, "calc/mutant"):  "package calc\n// mutated\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	ran = filepath.Join(t.TempDir(), "ran")
	t.Setenv("FAKE_RUN", ran)
	return root, ran
}

// runWrapped runs argv in root with env, and gives its exit code.
func runWrapped(t *testing.T, root string, argv []string, env ...string) (int, string) {
	t.Helper()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), string(out)
	}
	if err != nil {
		t.Fatalf("%q: %v", argv, err)
	}
	return 0, string(out)
}

// Pass one runs each mutant through todd's wrapper (#754): mutago's own run
// folds a timeout into killed (#410). The wrapper builds the mutant with an
// overlay, runs the selected tests up to todd's limit and tells mutago by
// exit code alone: 0 detected, 1 survived, 2 does not build (skipped), 4
// did not complete (timed out, or killed by a signal: SIGKILL from the OOM
// killer or todd's own -k, #1079; errored, so todd reruns it alone).
// mutago's own limit is off: a build is not the tests' time.
func TestWrapperExitCodes(t *testing.T) {
	root, ran := wrapperGo(t)
	argv, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, time.Second)

	if code, out := runWrapped(t, root, argv); code != 0 {
		t.Fatalf("mutagoRun: exit %d\n%s", code, out)
	}

	b, _ := os.ReadFile(ran)
	args := strings.Split(strings.TrimSpace(string(b)), "\n")
	wrapped := "--exec=sh .todd-exec.sh 1 ./calc ^(TestAdd)$"
	if !slices.Contains(args, wrapped) || !slices.Contains(args, "--exec-timeout=0") {
		t.Fatalf("go run %q; want %q and --exec-timeout=0", args, wrapped)
	}
	wrapper := []string{"sh", ".todd-exec.sh", "1", "./calc", "^(TestAdd)$"}
	mutant := []string{"MUTATE_ORIGINAL=calc/calc.go", "MUTATE_CHANGED=" + filepath.Join(root, "calc/mutant")}
	for _, c := range []struct {
		name string
		env  []string
		want int
	}{
		{"a test fails", []string{"FAKE_TESTS=exit 1"}, 0},
		{"the tests pass", []string{"FAKE_TESTS=exit 0"}, 1},
		{"it does not build", []string{"FAKE_BUILD=fail"}, 2},
		{"past the limit", []string{"FAKE_TESTS=sleep 3"}, 4},
		{"killed by SIGKILL (137)", []string{"FAKE_TESTS=exit 137"}, 4},
		{"killed by SIGTERM (143)", []string{"FAKE_TESTS=exit 143"}, 4},
	} {
		if code, out := runWrapped(t, root, wrapper, append(slices.Clone(mutant), c.env...)...); code != c.want {
			t.Errorf("%s: wrapper exit %d, want %d\n%s", c.name, code, c.want, out)
		}
	}
}

// Without todd's limit, the run times the unmutated tests of the package
// first, as mutago did, and gives each mutant twice that plus 10 s (a copy
// of Q84's rule for the no-preamble path, #754). Unmutated tests that fail
// stop the run before mutago, naming the package: a limit from a failing
// run is no limit. The clock is scripted (#975): start, the timing's start
// and end.
func TestWrapperTimesUnmutatedTests(t *testing.T) {
	root, ran := wrapperGo(t)
	clock := fakeClock(t)
	argv, _ := Go{}.Mutation("calc", nil)

	code, out := runWrapped(t, root, argv, "FAKE_TESTS=true", clock("10000000000", "11000000000", "13000000000"))

	b, _ := os.ReadFile(ran)
	if want := "--exec=sh .todd-exec.sh 14 ./calc"; code != 0 || !slices.Contains(strings.Split(string(b), "\n"), want) {
		t.Errorf("tests of 2 s: exit %d, go run %q; want %q\n%s", code, b, want, out)
	}

	_ = os.Remove(ran)
	code, out = runWrapped(t, root, argv, "FAKE_TESTS=exit 1", clock("10000000000", "11000000000"))

	if _, err := os.Stat(ran); code == 0 || err == nil || !strings.Contains(out, "./calc") {
		t.Errorf("failing tests: exit %d, mutago ran: %v; want a failure naming ./calc before mutago\n%s", code, err == nil, out)
	}
}
