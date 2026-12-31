package base

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// noEmptyRev is a port that fails the test when it is asked for a file at the
// empty rev, which is git's index.
type noEmptyRev struct {
	vcs.VCS
	t *testing.T
}

func (n noEmptyRev) File(root, rev, name string) ([]byte, error) {
	if rev == "" {
		n.t.Errorf("asked for %s at the empty rev", name)
	}
	return n.VCS.File(root, rev, name)
}

// A record without a Base has no second commit to look in (#1999).
func TestLastGreenFileAsksForNoEmptyRev(t *testing.T) {
	root, repo := vcstest.Committed(t, map[string]string{"a.txt": "1\n"})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"a.txt": "0\n"}, Step{Allowed: true, Green: true, Judged: true})
	r.Head = repo.HeadID

	if b, err := LastGreenFile(noEmptyRev{repo, t}, root, r, "a.txt"); b != nil || !errors.Is(err, ErrNoContent) {
		t.Errorf("got %q, %v; want ErrNoContent", b, err)
	}
}

// Only an error that is no answer about the file is a failed read (#2162).
func TestUnread(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, ""},
		{fs.ErrNotExist, ""},
		{NoContentError{}, ""},
		{vcs.ErrNoFile, ""},
		{vcs.ErrNoCommit, "git could not read a.txt at the last green (no such commit in the repository): run the same step again"},
		{errors.New("fatal: a lock"), "git could not read a.txt at the last green (fatal: a lock): run the same step again"},
	} {
		if got := Unread("a.txt", tc.err); got != tc.want {
			t.Errorf("Unread of %v: got %q, want %q", tc.err, got, tc.want)
		}
	}
}

// unreadOnce is a port whose first read of a file at a revision fails.
type unreadOnce struct {
	vcs.VCS
	asked *int
}

func (u unreadOnce) File(root, rev, name string) ([]byte, error) {
	if *u.asked++; *u.asked == 1 {
		return nil, errors.New("fatal: a lock")
	}
	return u.VCS.File(root, rev, name)
}

// A file that git fails to read at the last green is not new since then: the
// map would be of a tree without it. No map is written, and the next call
// writes the right one (#2162).
func TestLastGreenMappedWithoutAFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "other.toy": "other() {\n\techo 1\n}\n", "calc_test.toy": tested})
	fixture.WriteFile(t, filepath.Join(root, "other.toy"), "other() {\n\techo 2\n}\n")
	repo.OnDisk["other.toy"] = "other() {\n\techo 2\n}\n"
	c := runner.LoadConfig()
	c.Base = "HEAD"
	port := unreadOnce{repo, new(int)}

	problem := LastGreenMapped(port, toy.Toy{}, c, root)

	if want := "git could not read other.toy at the last green (fatal: a lock): run the same step again. If it ends here again, todd has no map of the last green"; problem != want {
		t.Errorf("problem %q, want %q", problem, want)
	}
	if m, ok := covcache.Read[covermap.Taken](root, mapFile); ok {
		t.Errorf("got the map %+v, want none", m)
	}
	if problem := LastGreenMapped(port, toy.Toy{}, c, root); problem != "" {
		t.Fatalf("the second call: problem %q, want none", problem)
	}
	if m, _ := covcache.Read[covermap.Taken](root, mapFile); !m.Tree.Holds("other.toy", []byte("other() {\n\techo 1\n}\n")) {
		t.Error("the second call: the map is not of other.toy at the last green")
	}
}

// The copy of the last green is a problem too when git fails to read a file
// of it (#2162).
func TestTreeKeptWithoutAFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	root, repo := vcstest.Committed(t, map[string]string{"a.txt": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")
	repo.OnDisk["a.txt"] = "2\n"

	dir, kept, problem := TreeKept(unreadOnce{repo, new(int)}, root, cycle.Rev("HEAD"))

	if dir != "" || kept != nil {
		t.Errorf("got the copy %q and the kept files %q, want none", dir, kept)
	}
	for _, want := range []string{"a.txt", "fatal: a lock", "again"} {
		if !strings.Contains(problem, want) {
			t.Errorf("problem %q, want %q in it", problem, want)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "todd-*")); len(left) != 0 {
		t.Errorf("the copy stays in %q", left)
	}
}
