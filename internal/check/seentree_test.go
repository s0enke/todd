package check

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

const (
	seenCalc  = "add() {\n\techo $(($1 + $2))\n}\n"
	seenTests = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	seenOther = "sub() {\n\techo $(($1 - $2))\n}\n"
)

// greenRepo is a repo with the record of its commit.
func greenRepo(t *testing.T) (root string, port vcstest.Memory, r base.Record) {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	files := map[string]string{"calc.toy": seenCalc, "calc_test.toy": seenTests, "other.toy": seenOther}
	root, port = vcstest.Committed(t, files)
	r, _ = base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	return root, port, r
}

// putFile writes content to file, on disk and in the repo of port.
func putFile(t *testing.T, port vcstest.Memory, root, file, content string) {
	t.Helper()
	fixture.WriteFile(t, filepath.Join(root, file), content)
	port.OnDisk[file] = content
}

// After a denied edit the seen tree is the tree without it: the edit after it
// makes no start, also where the record is of an older tree (#1700).
func TestDeniedEditIsNotInTheSeenTree(t *testing.T) {
	root, port, _ := greenRepo(t)
	wrong := seenTests + "test_own() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
	for _, step := range []struct{ does, file, content, verdict, cause string }{
		{"add a wrong test", "calc_test.toy", wrong, "allow", "red"},
		{"break the test that passes", "calc.toy", "add() {\n\techo 0\n}\n", "deny", "breaks-passing-test"},
		{"correct the test", "calc_test.toy", seenTests + "test_own() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n", "allow", "refactor"},
	} {
		got := Check(runwire.Broker, runwire.Kept, port, toy.Toy{}, runner.LoadConfig(), root, step.file, step.content)

		if got.Verdict != step.verdict || got.Cause != step.cause || got.Start != "" {
			t.Errorf("%s: got %s %q with start %q (%s), want %s %q with no start", step.does, got.Verdict, got.Cause, got.Start, got.Reason, step.verdict, step.cause)
		}
		if step.verdict == "allow" {
			putFile(t, port, root, step.file, step.content)
		}
	}
}

// meanwhile is toy that changes a file of the project when a check makes a
// coverage map run, as another program does.
type meanwhile struct {
	toy.Toy
	change func()
}

func (m meanwhile) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	m.change()
	return m.Toy.Units(limit, only)
}

// A check during which another code file changes saves nothing: the last green
// stays, and the next check makes a start (Q157, #1700).
func TestFileChangedDuringACheckIsNotSaved(t *testing.T) {
	root, port, r := greenRepo(t)
	edit := "add() {\n\techo $(($2 + $1))\n}\n"
	// Only the disk: the check may read the repo of port at the same time.
	l := meanwhile{change: func() { fixture.WriteFile(t, filepath.Join(root, "other.toy"), seenOther+"\n") }}

	got := Check(runwire.Broker, runwire.Kept, port, l, runner.LoadConfig(), root, "calc.toy", edit)

	if got.Verdict != "allow" || got.Start != "" {
		t.Errorf("got %s %q with start %q (%s), want an allow with no start", got.Verdict, got.Cause, got.Start, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, r) {
		t.Errorf("the last green moved: %+v, want %+v", now, r)
	}
	putFile(t, port, root, "other.toy", seenOther+"\n")
	putFile(t, port, root, "calc.toy", edit)
	if got := Check(runwire.Broker, runwire.Kept, port, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", seenCalc); got.Start != "green" {
		t.Errorf("the next check: %s %q with start %q (%s), want start green", got.Verdict, got.Cause, got.Start, got.Reason)
	}
}
