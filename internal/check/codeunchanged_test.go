package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A code-unchanged edit (Q85) is allowed at once: only formatting or
// comments toy does not act on change, so no test can change and no tool
// runs. Which changes keep the shape is cycle.TestSameCode's (#569).
func TestCodeUnchangedEditRunsNothing(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	makeStart(t, git.Adapter{}, toy.Toy{}, root)
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc.toy", strings.Replace(calc, "add() {", "# add adds.\nadd() {", 1))

	if got.Verdict != "allow" || got.Cause != "code-unchanged" {
		t.Errorf("got %s %q (reason %q), want allow code-unchanged", got.Verdict, got.Cause, got.Reason)
	}
	if runs := toolRuns(t, conf.Metrics); runs != 0 {
		t.Errorf("%d tool runs, want none", runs)
	}
}

// A code-unchanged edit to a test file is ignored too (Q85, #538).
func TestCodeUnchangedTestEditRunsNothing(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": test,
	})
	makeStart(t, git.Adapter{}, toy.Toy{}, root)
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", strings.Replace(test, "test_add() {", "# test_add adds two ints.\ntest_add() {", 1))

	if got.Verdict != "allow" || got.Cause != "code-unchanged" {
		t.Errorf("got %s %q (reason %q), want allow code-unchanged", got.Verdict, got.Cause, got.Reason)
	}
	if runs := toolRuns(t, conf.Metrics); runs != 0 {
		t.Errorf("%d tool runs, want none", runs)
	}
}

// A checkpoint whose changed code files all keep their shape since HEAD
// allows code-unchanged and runs nothing (Q85, #539); with no change, or a
// code change, it is judged as before. Which changes keep the shape is
// cycle.TestCodeUnchangedSince's (#569).
func TestCheckpointCodeUnchanged(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	comments := map[string]string{
		"calc.toy":      strings.Replace(calc, "add() {", "# add adds.\nadd() {", 1),
		"calc_test.toy": strings.Replace(test, "test_add() {", "# test_add adds.\ntest_add() {", 1),
	}
	for _, c := range []struct {
		name      string
		write     map[string]string
		unchanged bool
	}{
		{"comments only", comments, true},
		{"nothing changed", nil, false},
		{"a code change too", map[string]string{"calc.toy": comments["calc.toy"], "zero.toy": "zero() {\n\techo 1\n}\n"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy": calc, "calc_test.toy": test,
				"zero.toy": "zero() {\n\techo 0\n}\n",
			})
			for f, content := range c.write {
				fixture.WriteFile(t, filepath.Join(root, f), content)
			}
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "HEAD")

			if unchanged := got.Verdict == "allow" && got.Cause == "code-unchanged"; unchanged != c.unchanged {
				t.Errorf("got %s %q (reason %q), want code-unchanged: %v", got.Verdict, got.Cause, got.Reason, c.unchanged)
			}
			if runs := toolRuns(t, conf.Metrics); c.unchanged && runs != 0 {
				t.Errorf("%d tool runs, want none", runs)
			}
		})
	}
}

// unbuiltToy is toy whose toolchain leaves the code files under testdata
// out of every build, as Go's does (lang.Unbuilt).
type unbuiltToy struct{ toy.Toy }

func (unbuiltToy) Unbuilt(path string) bool { return strings.HasPrefix(path, "testdata/") }

// A code file the toolchain never builds (here under testdata) is data a
// test may read, comments included: a comment edit there is no
// code-unchanged edit.
func TestCodeUnchangedNotForUnbuiltFiles(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":       "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":  ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"testdata/a.toy": "a() {\n\t:\n}\n",
	})

	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, unbuiltToy{}, runner.LoadConfig(), root, "testdata/a.toy", "# want x\na() {\n\t:\n}\n"); got.Cause == "code-unchanged" {
		t.Errorf("got %+v, want it judged", got)
	}
	// An adapter that cannot tell (no lang.Unbuilt) sees code like any other.
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "testdata/a.toy", "# want x\na() {\n\t:\n}\n"); got.Cause != "code-unchanged" {
		t.Errorf("an adapter without Unbuilt: got %+v, want code-unchanged", got)
	}
}

// A file that does not parse, before or after the edit, has no shape to
// compare: the edit is judged as before.
func TestCodeUnchangedNeedsParsingFiles(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":  "add() {\n\techo $(($1 +\n",
		"other.toy": "other() {\n\t:\n}\n",
	})

	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", "add() {\n\techo $(($1 -\n"); got.Cause == "code-unchanged" {
		t.Errorf("got %+v, want it judged", got)
	}
}

// toolRuns counts the tool runs in metrics file path; no file, none.
func toolRuns(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for d := json.NewDecoder(strings.NewReader(string(b))); d.More(); {
		var rec struct{ Msg string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "tool run" {
			n++
		}
	}
	return n
}
