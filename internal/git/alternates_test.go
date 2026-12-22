package git

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// While a repo's objects are shown (#1571), the git commands of package git
// in that repo, and in a worktree of it, get them as alternates in their own
// env; a command in another repo, and one after done, get none.
func TestShownObjectsReachOnlyTheirReposCommands(t *testing.T) {
	a := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	b := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	wt := filepath.Join(t.TempDir(), "wt")
	fixture.Git(t, a, "worktree", "add", "--detach", wt, "HEAD")
	objects := t.TempDir()
	alternates := func(dir string) []string {
		cmd := command(dir, "status")
		if cmd.Dir != dir {
			t.Errorf("command in %s runs in %s", dir, cmd.Dir)
		}
		var got []string
		for _, e := range cmd.Env {
			if v, ok := strings.CutPrefix(e, "GIT_ALTERNATE_OBJECT_DIRECTORIES="); ok {
				got = append(got, v)
			}
		}
		return got
	}

	done := showObjects(a, objects)
	inA, inWorktree, inB := alternates(a), alternates(wt), alternates(b)
	done()
	after := alternates(a)

	if !slices.Equal(inA, []string{objects}) || !slices.Equal(inWorktree, []string{objects}) {
		t.Errorf("alternates in the repo %v, in its worktree %v; want %s in both", inA, inWorktree, objects)
	}
	if len(inB) != 0 || len(after) != 0 {
		t.Errorf("alternates in another repo %v, after done %v; want none", inB, after)
	}
}

// Two shows of one repo at once (two WithBase calls): the first one's done
// leaves the second one's objects, and the second one's done takes them.
func TestShownObjectsOfOneRepoStayUntilTheirOwnDone(t *testing.T) {
	a := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	first, second := t.TempDir(), t.TempDir()
	alternates := func() string {
		for _, e := range command(a, "status").Env {
			if v, ok := strings.CutPrefix(e, "GIT_ALTERNATE_OBJECT_DIRECTORIES="); ok {
				return v
			}
		}
		return ""
	}

	doneFirst := showObjects(a, first)
	doneSecond := showObjects(a, second)
	both := alternates()
	doneFirst()
	afterFirst := alternates()
	doneSecond()
	afterBoth := alternates()

	if want := first + string(filepath.ListSeparator) + second; both != want {
		t.Errorf("alternates while both are shown %q, want %q", both, want)
	}
	if afterFirst != second || afterBoth != "" {
		t.Errorf("alternates after the first done %q, after both %q; want %q and none", afterFirst, afterBoth, second)
	}
}
