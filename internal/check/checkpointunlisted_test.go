package check

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// failsAt is a port whose at-th list of the changes fails. It notes the root
// that this list was asked about.
type failsAt struct {
	vcs.VCS
	at    int
	asked *int
	about *string
}

func (f failsAt) fails(root string) error {
	if *f.asked++; *f.asked == f.at {
		*f.about = root
		return errors.New("fatal: a lock")
	}
	return nil
}

func (f failsAt) Changed(root, rev string) ([]string, error) {
	if err := f.fails(root); err != nil {
		return nil, err
	}
	return f.VCS.Changed(root, rev)
}

func (f failsAt) ChangedIn(root, base, tree, dir string) ([]string, error) {
	if err := f.fails(root); err != nil {
		return nil, err
	}
	return f.VCS.ChangedIn(root, base, tree, dir)
}

// A checkpoint in which git fails once to list the changes is a todd-error,
// never an allow, and the same step again gives the right verdict: the failed
// one moved no last green (#1570, #2161).
func TestCheckpointWithoutAListOfTheChangesNeverAllows(t *testing.T) {
	const (
		calc     = "add() {\n\techo $(($1 + $2))\n}\n"
		sub      = "sub() {\n\techo $(($1 - $2))\n}\n"
		weakened = ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n"
	)
	for name, changes := range map[string]map[string]string{
		"untested change":           {"calc.toy": calc + sub},
		"comment and untested file": {"calc.toy": "# note\n" + calc, "sub.toy": sub},
		"weakened test":             {"calc_test.toy": weakened},
	} {
		for _, staged := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/staged=%v", name, staged), func(t *testing.T) {
				neverAllows(t, changes, staged, func(at int, asked *int, about *string) vcs.VCS {
					return failsAt{git.Adapter{}, at, asked, about}
				})
			})
		}
	}
}

// neverAllows runs a checkpoint of changes once for each question that the
// port of failing counts in asked: its at-th one fails, and about is the root
// that it was asked about. Each run wants what wantWithoutAList says, and the
// same step again with a git that works the right verdict.
func neverAllows(t *testing.T, changes map[string]string, staged bool, failing func(at int, asked *int, about *string) vcs.VCS) {
	t.Helper()
	_, works := stepOf(t, changes, staged)
	right := works(git.Adapter{})
	if right.Verdict != "deny" || right.Cause == "todd-error" {
		t.Fatalf("with a git that works: got %+v, want a deny of the change", right)
	}
	for at := 1; ; at++ {
		root, step := stepOf(t, changes, staged)
		asked, about := 0, ""
		got := step(failing(at, &asked, &about))
		if asked < at {
			break // each question has failed once
		}
		wantWithoutAList(t, at, got, right, about == root)
		if again := step(git.Adapter{}); again.Verdict != right.Verdict || again.Cause != right.Cause {
			t.Errorf("question %d failed, the same step again: got %s %q, want %s %q", at, again.Verdict, again.Cause, right.Verdict, right.Cause)
		}
	}
}

// stepOf is a checkpoint of changes in a new project, at root, with a new
// cache: of the working tree, or of the staged tree.
func stepOf(t *testing.T, changes map[string]string, staged bool) (root string, step func(vcs.VCS) judge.Verdict) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root = treeOfProject(t, nil)
	for f, src := range changes {
		fixture.WriteFile(t, filepath.Join(root, f), src)
	}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
	if !staged {
		return root, func(v vcs.VCS) judge.Verdict { return CheckTree(v, toy.Toy{}, c, root, "HEAD") }
	}
	fixture.Git(t, root, "add", ".")
	tree := fixture.Git(t, root, "write-tree")
	return root, func(v vcs.VCS) judge.Verdict { return CheckTreeOf(v, toy.Toy{}, c, root, "HEAD", tree) }
}

// wantWithoutAList wants of got, the verdict when question at of git failed, a
// list of the changes or a read of a file: a todd-error with git's message and
// the way out for a question about the judged tree, and the right verdict for
// one about the copy of the base.
func wantWithoutAList(t *testing.T, at int, got, right judge.Verdict, judged bool) {
	t.Helper()
	cause := right.Cause
	if judged {
		cause = "todd-error"
	}
	if got.Verdict != "deny" || got.Cause != cause {
		t.Errorf("question %d failed: got %s %q, want deny %q", at, got.Verdict, got.Cause, cause)
	}
	if judged && (!strings.Contains(got.Reason, "fatal: a lock") || !strings.Contains(got.Reason, "run the same step again")) {
		t.Errorf("question %d failed: got the reason %q, want git's message and the way out", at, got.Reason)
	}
}
