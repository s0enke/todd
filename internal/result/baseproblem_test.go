package result

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// baseFails is toy with a units run that cannot run in a tree without the
// edit (no "# edited" in file), the base's: the first such run exits 3
// with no output, a problem; it leaves flag, and later ones run.
type baseFails struct {
	toy.Toy
	file, flag string
}

func (b baseFails) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	script := `f=$0 g=$1; shift; grep -qs '# edited' "$f" || [ -e "$g" ] || { : > "$g"; exit 3; }; exec "$@"`
	return append([]string{"sh", "-c", script, b.file, b.flag}, b.Toy.UnitsCommand(limit, units)...)
}

const editedZero = "# edited\nzero() {\n\techo 1\n}\n"

// A failing test makes the result red with no run at the base, on every path
// of State and AfterGreen: a base run that cannot run is no problem (#1703).
func TestFailureAsksNoBaseRun(t *testing.T) {
	helper := "# edited\n. ./zero.toy\nhelp() {\n\ttrue\n}\ntest_zero() {\n\thelp\n\t[ \"$(zero)\" = 0 ]\n}\n"
	for _, tc := range []struct {
		name      string
		file      string
		content   string
		affected  bool
		afterOnly bool
	}{
		{"all units", "zero.toy", editedZero, false, false},
		{"affected", "zero.toy", editedZero, true, false},
		{"helpers", "zero_test.toy", helper, false, false},
		{"after green", "zero.toy", editedZero, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := preexisting(t)
			c := config()
			c.T0 = true
			l := baseFails{file: tc.file, flag: filepath.Join(t.TempDir(), "ran")}
			files := map[string]string{tc.file: tc.content}

			run := func() (lang.Result, string) {
				s, problem := State(runwire.Kept, git.Adapter{}, l, c, root, files, tc.affected)
				return s.Result, problem
			}
			if tc.afterOnly {
				run = func() (lang.Result, string) {
					s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, c, root, files)
					return s.Result, problem
				}
			}

			if got, problem := run(); problem != "" || got != lang.Red {
				t.Errorf("got %v %q; want red: test_add fails", got, problem)
			}
		})
	}
}

// A failure of the dirty run makes the result red with no run at the base on
// the dirty paths of State and AfterGreen (#1703). The dirty run by name runs
// sub's test_add too (#1207).
func TestDirtyFailureAsksNoBaseRun(t *testing.T) {
	changed := "# edited\n. ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
	for _, after := range []bool{false, true} {
		root := preexistingInSub(t)
		c := config()
		c.T0 = true
		l := baseFails{file: "calc_test.toy", flag: filepath.Join(t.TempDir(), "ran")}
		files := map[string]string{"calc_test.toy": changed}

		s, problem := State(runwire.Kept, git.Adapter{}, l, c, root, files, true)
		if after {
			s, problem = AfterGreen(runwire.Kept, git.Adapter{}, l, c, root, files)
		}

		if problem != "" || s.Result != lang.Red {
			t.Errorf("after green %v: got %v %q; want red: sub's test_add fails", after, s.Result, problem)
		}
	}
}

// goneBase is a base with a file new since that is a directory with content
// on disk: the copy of its tree can't leave it out.
type goneBase struct{}

func (goneBase) File(vcs.VCS, string, string) ([]byte, error) { return nil, os.ErrNotExist }
func (goneBase) ChangedBy(vcs.VCS, string) []string           { return []string{"gone.toy"} }

// A base whose tree todd cannot copy is atBase's problem; no unit runs.
func TestAtBaseTreeProblem(t *testing.T) {
	root, _ := toyProject(t)
	if err := os.MkdirAll(filepath.Join(root, "gone.toy", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	results, problem := atBase(git.Adapter{}, toy.Toy{}, config(), root, goneBase{})([]lang.Unit{{Package: ".", Test: "test_add"}})

	if problem == "" || results != nil {
		t.Errorf("got %v %q; want a problem and no results", results, problem)
	}
}

// noneBase is a base with no change since.
type noneBase struct{}

func (noneBase) File(vcs.VCS, string, string) ([]byte, error) { return nil, errors.New("none") }
func (noneBase) ChangedBy(vcs.VCS, string) []string           { return nil }

// atBase removes the copy of the base's tree after its run.
func TestAtBaseRemovesTree(t *testing.T) {
	root, _ := toyProject(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	_, problem := atBase(git.Adapter{}, toy.Toy{}, config(), root, noneBase{})([]lang.Unit{{Package: ".", Test: "test_add"}})

	left, _ := filepath.Glob(filepath.Join(tmp, "todd-shadow-*"))
	if problem != "" || len(left) > 0 {
		t.Errorf("problem %q, left %v; want the tree removed", problem, left)
	}
	_ = os.RemoveAll(tmp)
}
