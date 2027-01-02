package runner

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// scriptedNames is toy whose run by name notes in log the dir it ran in, what
// calc.toy holds there and the names, and then runs script. cause, if set, is
// the cause of its result, and a run that printed a failure has one to log.
type scriptedNames struct {
	toy.Toy
	log, script, cause string
}

func (s scriptedNames) NamedTestsCommand(_ time.Duration, names []string) []string {
	return append([]string{"sh", "-c", `{ pwd -P; cat calc.toy; echo "$*"; } >> "$0"; ` + s.script, s.log}, names...)
}

func (s scriptedNames) Parse(stdout []byte) (lang.Result, string) {
	r, cause := s.Toy.Parse(stdout)
	if s.cause != "" {
		cause = s.cause
	}
	return r, cause
}

func (scriptedNames) FailedOutput(stdout []byte) []lang.Failure {
	if !strings.Contains(string(stdout), "fail ") {
		return nil
	}
	return []lang.Failure{{Package: ".", Test: "a", Lines: []string{string(stdout)}}}
}

// The plain run by name gives the run's result, its cause and each unit's
// result, and logs what failed (#802). It says that every package builds only
// if the run shows it (#1077): a test failed on its own, or the run exited 0.
// Output no one can read gives zero tests too, so the exit code decides there.
func TestPlainRunByName(t *testing.T) {
	a := lang.UnitID{".", "a"}
	passed, failed := map[lang.UnitID]bool{a: true}, map[lang.UnitID]bool{a: false}
	for _, tc := range []struct {
		name, script, cause string
		want                testrun.NamedA
		failures            int
	}{
		{"green", "echo pass a", "", testrun.NamedA{Result: lang.Green, Units: passed, Builds: true}, 0},
		{"green, exit 3", "echo pass a; exit 3", "", testrun.NamedA{Result: lang.Green, Units: passed}, 0},
		{"a test failed", "echo fail a; exit 1", "", testrun.NamedA{Result: lang.Red, Units: failed, Builds: true}, 1},
		{"a package failed outside its tests", "echo fail a; exit 1", "package-failed", testrun.NamedA{Result: lang.Red, Cause: "package-failed", Units: failed}, 1},
		{"zero tests", ":", "", testrun.NamedA{Result: lang.Amber, Cause: "zero-tests", Units: map[lang.UnitID]bool{}, Builds: true}, 0},
		{"output no one can read, exit 3", "echo garbled; exit 3", "", testrun.NamedA{Result: lang.Amber, Cause: "zero-tests", Units: map[lang.UnitID]bool{}}, 0},
		{"a package does not build, exit 0", "echo build-failed x", "", testrun.NamedA{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{".", ""}: false}}, 0},
		{"timed out, which gives no output", `echo fail a; echo printed >> "$0"; sleep 30`, "", testrun.NamedA{Result: lang.Amber, Cause: "zero-tests", Units: map[lang.UnitID]bool{}, TimedOut: true}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "") // the tests run on the host
			l := scriptedNames{log: filepath.Join(t.TempDir(), "log"), script: tc.script, cause: tc.cause}
			c := LoadConfig()
			var heard domaineventtest.Memory
			c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names
			if tc.want.TimedOut {
				c.After = afterFileHas(t, l.log, "printed") // the limit fires once the failure is out
			}

			got := plainResults{git.Adapter{}, l, c}.Named(testrun.NamedQ{
				Root:  fixture.Committed(t, map[string]string{"calc.toy": "of the root\n"}),
				Names: []string{"a", "b"},
			})

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("answer %+v, want %+v", got, tc.want)
			}
			if failures := eventsOf[domainevent.TestFailed](&heard); len(failures) != tc.failures {
				t.Errorf("failed tests %+v, want %d", failures, tc.failures)
			}
		})
	}
}

// The plain run by name runs in a shadow copy of its own with the files set,
// which it removes, or in the caller's copy, which stays.
func TestPlainRunByNameRunsInACopy(t *testing.T) {
	callers, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(callers, "calc.toy"), []byte("of the copy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, dir, content string }{
		{"its own copy", "", "of the edit"},
		{"the caller's copy", callers, "of the copy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "") // the tests run on the host
			l := scriptedNames{log: filepath.Join(t.TempDir(), "log"), script: "echo pass a"}

			got := plainResults{git.Adapter{}, l, LoadConfig()}.Named(testrun.NamedQ{
				Root:  fixture.Committed(t, map[string]string{"calc.toy": "of the root\n"}),
				Files: map[string]string{"calc.toy": "of the edit\n"},
				Names: []string{"a", "b"},
				Dir:   tc.dir,
			})

			ran := toytest.AskedLines(t, l.log)
			if got.Problem != "" || len(ran) != 3 || ran[1] != tc.content || ran[2] != "a b" {
				t.Fatalf("ran %q, answer %+v; want one run of a and b with %q", ran, got, tc.content)
			}
			_, err := os.Stat(ran[0])
			if tc.dir == "" && !os.IsNotExist(err) {
				t.Errorf("its copy %s is still there (%v)", ran[0], err)
			}
			if tc.dir != "" && (err != nil || ran[0] != tc.dir) {
				t.Errorf("ran in %s (%v), want in %s, which stays", ran[0], err, tc.dir)
			}
		})
	}
}

// A run by name that cannot start, or has no copy to run in, is a problem and
// shows nothing of the build.
func TestPlainRunByNameProblems(t *testing.T) {
	t.Setenv("TODD_EXEC", "") // the tests run on the host
	l := scriptedNames{log: filepath.Join(t.TempDir(), "log"), script: "echo pass a"}
	root := fixture.Committed(t, map[string]string{"calc.toy": "of the root\n"})
	done := make(chan struct{})
	close(done)
	cancelled := LoadConfig()
	cancelled.Done = done
	const start, end = "todd could not run the tests (", "): check TODD_EXEC and that Docker or the toolchain runs"

	got := plainResults{git.Adapter{}, l, cancelled}.Named(testrun.NamedQ{Root: root, Names: []string{"a"}})
	if !strings.HasPrefix(got.Problem, start) || !strings.HasSuffix(got.Problem, end) || got.Builds || got.TimedOut {
		t.Errorf("stopped before it started: answer %+v, want a problem", got)
	}

	missing := filepath.Join(t.TempDir(), "gone")
	got = plainResults{git.Adapter{}, l, LoadConfig()}.Named(testrun.NamedQ{Root: missing, Names: []string{"a"}})
	if !strings.HasPrefix(got.Problem, "todd could not copy the project") {
		t.Errorf("a root that cannot be copied: answer %+v, want a problem", got)
	}
	if ran := toytest.AskedLines(t, l.log); ran != nil {
		t.Errorf("ran %q, want no run", ran)
	}
}
