package check

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// unreadAt is a port whose at-th read of a file at a revision fails. It notes
// the root that this read was asked about.
type unreadAt struct {
	vcs.VCS
	at    int
	asked *int
	about *string
}

func (u unreadAt) File(root, rev, name string) ([]byte, error) {
	if *u.asked++; *u.asked == u.at {
		*u.about = root
		return nil, errors.New("fatal: a lock")
	}
	return u.VCS.File(root, rev, name)
}

// A checkpoint in which git fails once to read a file of the base is a
// todd-error, never an allow or a crash, and the same step again gives the
// right verdict (#1570, #2162). A weakened test beside a changed production
// file passed this sweep too, but it is left out for its time, as in the sweep
// of all lists. TestUnchangedSinceWithoutTheFileOfAMovedMutant (refactor) pins
// the crash that it found.
func TestCheckpointWithoutAFileOfTheBaseNeverAllows(t *testing.T) {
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
				neverAllowsInMemory(t, changes, staged, func(port vcs.VCS, at int, asked *int, about *string) vcs.VCS {
					return unreadAt{port, at, asked, about}
				})
			})
		}
	}
}

// A folder or a submodule at the base that is a file now is no failure of git:
// the checkpoint gives the verdict of the change (#2162).
func TestCheckpointOfAFileThatWasNoFile(t *testing.T) {
	for name, was := range map[string]func(t *testing.T, root string){
		"a folder": func(t *testing.T, root string) {
			fixture.WriteFile(t, filepath.Join(root, "sub.toy", "a.txt"), "a\n")
			fixture.Git(t, root, "add", ".")
		},
		"a submodule": func(t *testing.T, root string) {
			fixture.Git(t, root, "update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+",sub.toy")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root := treeOfProject(t, nil)
			was(t, root)
			fixture.Git(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "no file")
			if err := os.RemoveAll(filepath.Join(root, "sub.toy")); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "sub.toy"), "sub() {\n\techo $(($1 - $2))\n}\n")

			got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD")

			if got.Verdict != "deny" || got.Cause != "untested-change" {
				t.Errorf("got %+v, want deny untested-change", got)
			}
		})
	}
}
