package check

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// earlierJudged is a project whose earlier commit is judged against HEAD:
// a.toy differs, HEAD's b.toy is gone and c.toy, not on the project's disk,
// is new. dir holds the earlier commit's files.
func earlierJudged(t *testing.T) (project vcstest.Memory, revs vcstest.Revs, dir string) {
	t.Helper()
	project, revs = vcstest.State{
		Tracked:   []string{"a.toy", "b.toy", "same.toy"},
		Untracked: []string{"new.toy"},
		Ignored:   []string{"ignored.txt"},
		Disk:      map[string]string{"same.toy": "edited\n"},
		Earlier:   map[string]string{"a.toy": "old\n", "c.toy": "c\n", "same.toy": "same.toy\n"},
	}.Memory(t, "/repo")
	dir = t.TempDir()
	if _, err := project.ReadTree("/repo", revs.Earlier, dir); err != nil {
		t.Fatal(err)
	}
	return project, revs, dir
}

// The view answers for the judged dir as a checkout of the base that holds
// the tree's files (#978): the changes are the tree's against the base, not
// the project's on disk, and a file is the base's under each revision's name.
func TestTreeViewAnswersForTheJudgedDir(t *testing.T) {
	project, revs, dir := earlierJudged(t)

	v, err := viewOf(project, "/repo", revs.Head, revs.Earlier, dir)
	if err != nil {
		t.Fatalf("viewOf cannot tell the changes: %v", err)
	}
	fixture.WriteFile(t, filepath.Join(dir, "ignored.txt"), "copied later")

	changed, err := v.Changed(dir, "HEAD")
	slices.Sort(changed)
	if want := []string{"a.toy", "b.toy", "c.toy"}; err != nil || !slices.Equal(changed, want) {
		t.Errorf("Changed = %q, %v; want %q", changed, err, want)
	}
	files, ok := v.Files(dir)
	slices.Sort(files)
	if want := []string{"a.toy", "c.toy", "same.toy"}; !ok || !slices.Equal(files, want) {
		t.Errorf("Files = %q, %v; want the tree's, %q", files, ok, want)
	}
	if got, err := v.File(dir, revs.Earlier, "a.toy"); err != nil || string(got) != "a.toy\n" {
		t.Errorf("File of a.toy = %q, %v; want the base's", got, err)
	}
	if !v.Knows(dir, "main") {
		t.Error("Knows no revision of the judged dir")
	}
	for name, want := range map[string]bool{"a.toy": true, "same.toy": false} {
		if got, err := v.Differs(dir, "HEAD", name); got != want || err != nil {
			t.Errorf("Differs(%s) = %v, %v; want %v", name, got, err, want)
		}
	}
}

// Differs is about a file of the base or the tree, as git diff is (#978): a
// file beside the tree's is a change, and differs from nothing.
func TestTreeViewDiffersOnlyInFilesOfTheBaseOrTheTree(t *testing.T) {
	project, revs, dir := earlierJudged(t)
	v, _ := viewOf(project, "/repo", revs.Head, revs.Earlier, dir)
	fixture.WriteFile(t, filepath.Join(dir, "copied.lock"), "copied")

	if got, _ := v.Changed(dir, "HEAD"); !slices.Contains(got, "copied.lock") {
		t.Fatalf("Changed = %q, want copied.lock in it", got)
	}
	for name, want := range map[string]bool{"copied.lock": false, "b.toy": true, "c.toy": true} {
		if got, err := v.Differs(dir, "HEAD", name); got != want || err != nil {
			t.Errorf("Differs(%s) = %v, %v; want %v", name, got, err, want)
		}
	}
}

// namesIn is a port whose ChangedIn names these files.
type namesIn struct {
	vcs.VCS
	names []string
}

func (n namesIn) ChangedIn(string, string, string, string) ([]string, error) {
	return n.names, nil
}

// A file differs when git names it and the judged dir has not the base's
// bytes (#978): same.toy is named for its line endings alone, and a.toy, not
// named, has those of a checkout. One gone in the tree differs, also with the
// project's copy in the dir, and so does an empty one new in the tree.
func TestTreeViewDiffersByContent(t *testing.T) {
	project, revs, dir := earlierJudged(t)
	fixture.WriteFile(t, filepath.Join(dir, "empty.toy"), "")
	v, _ := viewOf(namesIn{project, []string{"same.toy", "b.toy", "empty.toy"}}, "/repo", revs.Head, revs.Earlier, dir)
	fixture.WriteFile(t, filepath.Join(dir, "b.toy"), "b.toy\n")

	for name, want := range map[string]bool{"same.toy": false, "a.toy": false, "b.toy": true, "empty.toy": true} {
		if got, err := v.Differs(dir, "HEAD", name); got != want || err != nil {
			t.Errorf("Differs(%s) = %v, %v; want %v", name, got, err, want)
		}
	}
}

// A root that is not the judged dir is the project's port's to answer (#978).
func TestTreeViewPassesAnotherRootOn(t *testing.T) {
	project, revs, dir := earlierJudged(t)
	v, _ := viewOf(project, "/repo", revs.Head, revs.Earlier, dir)

	if got, err := v.Changed("/repo", revs.Head); err != nil || !slices.Equal(got, []string{"same.toy", "new.toy"}) {
		t.Errorf("Changed = %q, %v; want the project's same.toy and new.toy", got, err)
	}
	if got, _ := v.Files("/repo"); !slices.Contains(got, "b.toy") {
		t.Errorf("Files = %q, want the project's", got)
	}
	if got, err := v.File("/repo", revs.Earlier, "a.toy"); err != nil || string(got) != "old\n" {
		t.Errorf("File of a.toy = %q, %v; want the earlier commit's", got, err)
	}
	if v.Knows("/repo", "main") || !v.Knows("/repo", revs.Earlier) {
		t.Error("Knows is not the project's answer: the earlier commit, and no main")
	}
	for name, want := range map[string]bool{"a.toy": false, "same.toy": true} {
		if got, err := v.Differs("/repo", revs.Head, name); got != want || err != nil {
			t.Errorf("Differs(%s) = %v, %v; want the project's %v", name, got, err, want)
		}
	}
	if got := v.IgnoredBy("/repo", "c.toy"); len(got) != 0 {
		t.Errorf("IgnoredBy = %v, want none: the project has no c.toy", got)
	}
}

// asksExcludes is a port that notes each name Excludes is asked for.
type asksExcludes struct {
	vcs.VCS
	asked *[]string
}

func (a asksExcludes) Excludes(patterns, name string) bool {
	*a.asked = append(*a.asked, name)
	return a.VCS.Excludes(patterns, name)
}

// noSet is a port whose IgnoredBy has no answer: the Git adapter's without a
// temp file.
type noSet struct{ vcs.VCS }

func (noSet) IgnoredBy(string, string) map[string]bool { return nil }

// Patterns match the judged tree's files too that the project does not have
// (#978): only those are asked for one by one, and none without patterns.
func TestTreeViewIgnoredBySeesTheTreesOwnFiles(t *testing.T) {
	project, revs, dir := earlierJudged(t)
	for patterns, want := range map[string]struct {
		set   map[string]bool
		asked []string
	}{
		"a.toy":        {map[string]bool{"a.toy": true}, []string{"c.toy"}},
		"a.toy\nc.toy": {map[string]bool{"a.toy": true, "c.toy": true}, []string{"c.toy"}},
		"":             {map[string]bool{}, nil},
	} {
		var asked []string
		v, _ := viewOf(asksExcludes{project, &asked}, "/repo", revs.Head, revs.Earlier, dir)

		if got := v.IgnoredBy(dir, patterns); !maps.Equal(got, want.set) || !slices.Equal(asked, want.asked) {
			t.Errorf("IgnoredBy(%q) = %v, asked %q; want %v, asked %q", patterns, got, asked, want.set, want.asked)
		}
	}
	v, _ := viewOf(noSet{project}, "/repo", revs.Head, revs.Earlier, dir)
	if got := v.IgnoredBy(dir, "c.toy"); !maps.Equal(got, map[string]bool{"c.toy": true}) {
		t.Errorf("IgnoredBy with no answer of the project = %v, want c.toy", got)
	}
}

// A link of the tree is one of its files, an empty dir has none, and a dir
// that is not there or a base the port does not know gives no view (#978).
func TestViewOfTheTreesFiles(t *testing.T) {
	project, revs, dir := earlierJudged(t)
	if err := os.Symlink("a.toy", filepath.Join(dir, "link.toy")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(dir, "d", "e.toy"), "e")

	v, _ := viewOf(project, "/repo", revs.Head, revs.Earlier, dir)
	if got, _ := v.Files(dir); !slices.Contains(got, "link.toy") || !slices.Contains(got, "d/e.toy") || slices.Contains(got, "d") {
		t.Errorf("Files = %q, want link.toy and d/e.toy in it, and no dir", got)
	}

	gone := filepath.Join(dir, "gone")
	v, err := viewOf(project, "/repo", revs.Head, revs.Earlier, gone)
	if got, listed := v.Files(gone); err == nil || !listed || len(got) != 0 {
		t.Errorf("Files of a dir that is not there = %q, %v, %v; want none, and no view", got, listed, err)
	}
	empty := t.TempDir()
	v, err = viewOf(project, "/repo", revs.Head, revs.Earlier, empty)
	if got, listed := v.Files(empty); err != nil || !listed || len(got) != 0 {
		t.Errorf("Files of an empty dir = %q, %v, %v; want none", got, listed, err)
	}

	if _, err := viewOf(project, "/repo", "nope", revs.Earlier, dir); err == nil {
		t.Error("an unknown base: viewOf says it can tell the changes")
	}
}
