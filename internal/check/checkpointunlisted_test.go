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

// failsAt is a port whose at-th list of the changes fails.
type failsAt struct {
	vcs.VCS
	at    int
	asked *int
}

func (f failsAt) fails() error {
	if *f.asked++; *f.asked == f.at {
		return errors.New("fatal: a lock")
	}
	return nil
}

func (f failsAt) Changed(root, rev string) ([]string, error) {
	if err := f.fails(); err != nil {
		return nil, err
	}
	return f.VCS.Changed(root, rev)
}

func (f failsAt) ChangedIn(root, base, tree, dir string) ([]string, error) {
	if err := f.fails(); err != nil {
		return nil, err
	}
	return f.VCS.ChangedIn(root, base, tree, dir)
}

// A checkpoint in which git fails once to list the changes never allows a
// change that it must deny, and the same step again gives the right verdict:
// the failed one moved no last green (#1570, #2161).
func TestCheckpointWithoutAListOfTheChangesNeverAllows(t *testing.T) {
	const (
		calc     = "add() {\n\techo $(($1 + $2))\n}\n"
		sub      = "sub() {\n\techo $(($1 - $2))\n}\n"
		weakened = ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n"
	)
	for name, changes := range map[string]map[string]string{
		"untested change":                   {"calc.toy": calc + sub},
		"comment and untested file":         {"calc.toy": "# note\n" + calc, "sub.toy": sub},
		"weakened test":                     {"calc_test.toy": weakened},
		"weakened test and comment in code": {"calc.toy": "# note\n" + calc, "calc_test.toy": weakened},
	} {
		for _, staged := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/staged=%v", name, staged), func(t *testing.T) {
				// step judges the change in a new project, with a new cache.
				step := func() func(vcs.VCS) judge.Verdict {
					t.Setenv("XDG_CACHE_HOME", t.TempDir())
					root := treeOfProject(t, nil)
					for f, src := range changes {
						fixture.WriteFile(t, filepath.Join(root, f), src)
					}
					tree := ""
					if staged {
						fixture.Git(t, root, "add", ".")
						tree = fixture.Git(t, root, "write-tree")
					}
					return func(v vcs.VCS) judge.Verdict {
						c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
						if staged {
							return CheckTreeOf(v, toy.Toy{}, c, root, "HEAD", tree)
						}
						return CheckTree(v, toy.Toy{}, c, root, "HEAD")
					}
				}
				right := step()(git.Adapter{})
				if right.Verdict != "deny" || right.Cause == "todd-error" {
					t.Fatalf("with a git that works: got %+v, want a deny of the change", right)
				}
				for at := 1; ; at++ {
					judged, asked := step(), 0
					got := judged(failsAt{git.Adapter{}, at, &asked})
					if asked < at {
						break // each list has failed once
					}
					if got.Verdict != "deny" {
						t.Errorf("list %d failed: got %s %q, want a deny", at, got.Verdict, got.Cause)
					}
					if got.Cause == "todd-error" && (!strings.Contains(got.Reason, "fatal: a lock") || !strings.Contains(got.Reason, "run the same step again")) {
						t.Errorf("list %d failed: got the reason %q, want git's message and the way out", at, got.Reason)
					}
					if again := judged(git.Adapter{}); again.Verdict != right.Verdict || again.Cause != right.Cause {
						t.Errorf("list %d failed, the same step again: got %s %q, want %s %q", at, again.Verdict, again.Cause, right.Verdict, right.Cause)
					}
				}
			})
		}
	}
}
