package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

var bashWriteFiles = map[string]string{
	"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
	"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
}

// bashWriteCall is a green toy project's store and the call that wrote
// content to file in it, as Bash would, compared.
func bashWriteCall(t *testing.T, file, content string) (git.Store, vcs.Call) {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := fixture.Committed(t, bashWriteFiles)
	r, _ := base.Next(toy.Toy{}, base.Record{}, bashWriteFiles, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	s := git.Store{Root: root, Dir: t.TempDir()}
	if err := s.Snapshot("call"); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, file), content)
	c, err := s.Compare("call", func(path string) bool { return toy.Toy{}.Classify(path) != lang.Other })
	if err != nil {
		t.Fatal(err)
	}
	return s, c
}

// A Bash call's one code file is judged as a Write of its content (#1545):
// a new failing test is allowed, and its content stays on disk.
func TestBashWriteAllowsARedTestAndKeepsIt(t *testing.T) {
	red := bashWriteFiles["calc_test.toy"] + "test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n"
	s, c := bashWriteCall(t, "calc_test.toy", red)

	got := BashWrite(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, c)

	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q (reason %q), want allow red", got.Verdict, got.Cause, got.Reason)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc_test.toy")); string(b) != red {
		t.Errorf("calc_test.toy = %q, want the call's content", b)
	}
}

// A Write the check denies leaves the file put back, with the check's
// verdict: code with no failing test for it.
func TestBashWriteDeniesAndPutsBack(t *testing.T) {
	s, c := bashWriteCall(t, "calc.toy", bashWriteFiles["calc.toy"]+"sub() {\n\techo $(($1 - $2))\n}\n")

	got := BashWrite(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, c)

	if got.Verdict != "deny" || got.Cause == "todd-error" {
		t.Errorf("got %s %q (reason %q), want the check's deny", got.Verdict, got.Cause, got.Reason)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc.toy")); string(b) != bashWriteFiles["calc.toy"] {
		t.Errorf("calc.toy = %q, want it put back", b)
	}
}

// A call whose trees the store can't read is a todd-error.
func TestBashWriteOfAnUnreadableCallIsAToddError(t *testing.T) {
	s, c := bashWriteCall(t, "calc_test.toy", "changed\n")
	c.Before, c.After = "no-such-tree", "no-such-tree"

	got := BashWrite(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, c)

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "Bash") {
		t.Errorf("got %s %q (reason %q), want a todd-error naming the Bash call", got.Verdict, got.Cause, got.Reason)
	}
}

// A call that is no Write of one code file is a todd-error, and goes back:
// its second file would go through no check.
func TestBashWriteOfACallThatIsNoWriteIsAToddError(t *testing.T) {
	red := bashWriteFiles["calc_test.toy"] + "test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n"
	s, c := bashWriteCall(t, "calc_test.toy", red)
	c.Changes = append(c.Changes, vcs.Change{Path: "calc.toy", Status: vcs.Modified})

	got := BashWrite(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, c)

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "one code file") {
		t.Errorf("got %s %q (reason %q), want a todd-error that the call is no Write of one code file", got.Verdict, got.Cause, got.Reason)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc_test.toy")); string(b) != bashWriteFiles["calc_test.toy"] {
		t.Errorf("calc_test.toy = %q, want it put back", b)
	}
}

// An allowed write that comes back other than judged is a todd-error and
// goes back (roborev 1666): here a writer the call left running changed
// the file after the bracket's snapshot.
func TestBashWriteThatComesBackOtherThanJudgedIsAToddError(t *testing.T) {
	s, c := bashWriteCall(t, "calc_test.toy", bashWriteFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(s.Root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"test_mul() {\n\t[ \"$(add 2 2)\" = 5 ]\n}\n")

	got := BashWrite(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, c)

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "as judged") {
		t.Errorf("got %s %q (reason %q), want a todd-error that the write came back other than judged", got.Verdict, got.Cause, got.Reason)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc_test.toy")); string(b) != bashWriteFiles["calc_test.toy"] {
		t.Errorf("calc_test.toy = %q, want it put back", b)
	}
}

// An allowed write that can't be brought back is a todd-error: here the
// store can't read the tree after the call. The content judged is the
// one on disk, as the call left it.
func TestBashWriteThatCantBeBroughtBackIsAToddError(t *testing.T) {
	s, c := bashWriteCall(t, "calc_test.toy", bashWriteFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n")
	c.After = "no-such-tree"

	got := BashWrite(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, c)

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "bring back") {
		t.Errorf("got %s %q (reason %q), want a todd-error that the write can't be brought back", got.Verdict, got.Cause, got.Reason)
	}
}

// An added empty file that can't be brought back is a todd-error too:
// the file read back is missing, which is no empty file.
func TestBashWriteOfAnEmptyFileThatCantBeBroughtBackIsAToddError(t *testing.T) {
	s, c := bashWriteCall(t, "empty_test.toy", "")
	c.After = "no-such-tree"

	got := BashWrite(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, c)

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "bring back") {
		t.Errorf("got %s %q (reason %q), want a todd-error that the write can't be brought back", got.Verdict, got.Cause, got.Reason)
	}
}
