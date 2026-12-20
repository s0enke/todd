package git

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/gittest"
	"github.com/s0enke/todd/internal/vcs"
)

// A repo with no commit and no index yet brackets too.
func TestAFreshRepo(t *testing.T) {
	dir := t.TempDir()
	gittest.GitIn(t, dir, "init", "-q")
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// x\n"})

	c, err := s.Compare("call-1", gittest.IsGo)

	want := []vcs.Change{{Path: "a.go", Status: vcs.Modified}}
	if err != nil || !reflect.DeepEqual(c.Changes, want) {
		t.Errorf("changes %v (%v), want %v", c.Changes, err, want)
	}
}

// A file git tracks counts though .gitignore lists it, as git counts it,
// in the first call and in the next.
func TestATrackedIgnoredFileCounts(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n", ".gitignore": "gen.go\n"})
	gittest.Write(t, dir, map[string]string{"gen.go": "package a\n"})
	gittest.GitIn(t, dir, "add", "-f", "gen.go")
	s := store(t, dir)
	for i, content := range []string{"package a\n// one\n", "package a\n// two\n"} {
		id := []string{"call-1", "call-2"}[i]
		if err := s.Snapshot(id); err != nil {
			t.Fatal(err)
		}
		gittest.Write(t, dir, map[string]string{"gen.go": content})

		c, err := s.Compare(id, gittest.IsGo)

		want := []vcs.Change{{Path: "gen.go", Status: vcs.Modified}}
		if err != nil || !reflect.DeepEqual(c.Changes, want) {
			t.Errorf("%s: changes %v (%v), want %v", id, c.Changes, err, want)
		}
	}
}

// A snapshot is compared once: Compare drops it.
func TestCompareDropsTheSnapshot(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Compare("call-1", gittest.IsGo); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Compare("call-1", gittest.IsGo); err == nil {
		t.Error("second compare: no error")
	}
}

// A call that changes only docs changes no code.
func TestCompareIgnoresADocsOnlyChange(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n", "README.md": "a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"README.md": "b\n", "notes.txt": "n\n"})

	c, err := s.Compare("call-1", gittest.IsGo)

	if err != nil || len(c.Changes) != 0 {
		t.Errorf("changes %v (%v), want none", c.Changes, err)
	}
}

// In a project below the repo's top, paths are relative to the project.
func TestCompareInASubdirIsRelativeToIt(t *testing.T) {
	top := gittest.Repo(t, map[string]string{"p/a.go": "package a\n", "other/x.go": "package x\n"})
	dir := filepath.Join(top, "p")
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, top, map[string]string{"p/a.go": "package a\n// x\n", "other/x.go": "package x\n// x\n"})

	c, err := s.Compare("call-1", gittest.IsGo)

	want := []vcs.Change{{Path: "a.go", Status: vcs.Modified}}
	if err != nil || !reflect.DeepEqual(c.Changes, want) {
		t.Errorf("changes %v (%v), want %v", c.Changes, err, want)
	}
}

// The changed code paths between the snapshot before a call and the tree
// after it: modified, added and deleted; a doc's change is no code.
func TestCompareNamesTheChangedCode(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n", "a_test.go": "package a\n", "gone.go": "package a\n", "README.md": "a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a_test.go": "package a\n\n// x\n", "sub/b.go": "package b\n", "README.md": "b\n"})
	if err := os.Remove(filepath.Join(dir, "gone.go")); err != nil {
		t.Fatal(err)
	}

	c, err := s.Compare("call-1", gittest.IsGo)

	if err != nil {
		t.Fatal(err)
	}
	want := []vcs.Change{{Path: "a_test.go", Status: vcs.Modified}, {Path: "gone.go", Status: vcs.Deleted}, {Path: "sub/b.go", Status: vcs.Added}}
	if !reflect.DeepEqual(c.Changes, want) {
		t.Errorf("changes %v, want %v", c.Changes, want)
	}
	if c.RefsMoved {
		t.Error("refs moved, want not: nothing was committed")
	}
}

// A call that moves a ref (a commit, a stash) is reported: the tree's
// change may be git's, which a put-back of files would undo half.
func TestCompareSaysWhenARefMoved(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// x\n"})
	gittest.GitIn(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "stash", "-q")

	c, err := s.Compare("call-1", gittest.IsGo)

	if err != nil || !c.RefsMoved {
		t.Errorf("refs moved = %v (%v), want true: git stash wrote refs/stash", c.RefsMoved, err)
	}
}

// A checkout that moves only HEAD is a moved ref too.
func TestCompareSaysWhenHEADMoved(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// x\n"})
	gittest.GitIn(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "two")
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.GitIn(t, dir, "checkout", "-q", "--detach", "HEAD~1")

	c, err := s.Compare("call-1", gittest.IsGo)

	if err != nil || !c.RefsMoved {
		t.Errorf("refs moved = %v (%v), want true: HEAD moved", c.RefsMoved, err)
	}
}

// A snapshot whose objects are gone can't be compared: an error.
func TestCompareWithTheSnapshotsObjectsGoneFails(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// dirty\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(s.Dir, "objects")); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})

	if c, err := s.Compare("call-1", gittest.IsGo); err == nil {
		t.Errorf("compare without the snapshot's objects: no error, changes %v", c.Changes)
	}
}

// A compare with no snapshot for the call is an error: todd can't tell
// what the call changed.
func TestCompareWithoutASnapshotFails(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)

	if _, err := s.Compare("never", gittest.IsGo); err == nil {
		t.Error("compare without a snapshot: no error")
	}
}

// A tree git can't read is an error of its own, not a path it lacks: a
// judge must not read it as empty.
func TestFileOfABadTreeFails(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})

	_, err := store(t, dir).File("no-such-tree", "a.go")

	if err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("File = %v, want an error other than not-exist", err)
	}
}

// A path the tree lacks (a file the call added) is fs.ErrNotExist, as the
// last green says of a file it lacks, so a judge reads both as empty.
func TestFileOfAPathTheTreeLacksIsNotExist(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"b.go": "package a\n"})
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.File(c.Before, "b.go")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("File = %v, want fs.ErrNotExist", err)
	}
}

// File reads a path as a snapshot's tree holds it: a judge reads the tree
// before the call there.
func TestFileReadsASnapshotsTree(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// dirty\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.File(c.Before, "a.go")

	if err != nil || string(got) != "package a\n// dirty\n" {
		t.Errorf("File = %q (%v), want the dirty content", got, err)
	}
}

// Put back touches only the call's code paths: a doc it changed stays.
func TestPutBackLeavesOtherFiles(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n", "README.md": "a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// x\n", "README.md": "b\n"})
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	if got := gittest.Read(t, dir, "README.md"); got != "b\n" {
		t.Errorf("README.md = %q, want the call's b", got)
	}
}

// Put back restores the tree before the call: a modified file's content, a
// deleted file, and removes an added one. Content that was uncommitted
// before the call (a dirty file, an untracked file) comes back as it was.
func TestPutBackRestoresTheTreeBeforeTheCall(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n", "a_test.go": "package a\n"})
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n\n// dirty\n", "new_test.go": "package a\n// untracked\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n\n// by bash\n", "added.go": "package a\n"})
	for _, f := range []string{"a_test.go", "new_test.go"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]string{"a.go": "package a\n\n// dirty\n", "a_test.go": "package a\n", "new_test.go": "package a\n// untracked\n"} {
		if got := gittest.Read(t, dir, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "added.go")); !os.IsNotExist(err) {
		t.Errorf("added.go is still there (%v)", err)
	}
}

// Redo makes a put-back call's paths what the call left (#1545): a
// changed file's content and an added file come back, with their mode.
func TestRedoBringsBackTheCallsChanges(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n\n// by bash\n", "added.go": "package a\n"})
	if err := os.Chmod(dir+"/added.go", 0o755); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	if err := s.Redo(c); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]string{"a.go": "package a\n\n// by bash\n", "added.go": "package a\n"} {
		if got := gittest.Read(t, dir, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if info, err := os.Stat(dir + "/added.go"); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("added.go: %v, %v; want it executable, as the call left it", info, err)
	}
}

// Redo of a deletion fails though a later snapshot put the path in the
// store's index: it never removes a put-back file (roborev 1636).
func TestRedoOfADeletedPathAfterAnotherSnapshotFails(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dir + "/a.go"); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}
	if err := s.Snapshot("call-2"); err != nil {
		t.Fatal(err)
	}

	if err := s.Redo(c); err == nil {
		t.Error("Redo = nil, want an error: a deletion is no Write")
	}
	if got := gittest.Read(t, dir, "a.go"); got != "package a\n" {
		t.Errorf("a.go = %q, want it as put back", got)
	}
}

// A deleted path is no Write: Redo of it fails, and the put-back file
// stays (roborev 1630).
func TestRedoOfADeletedPathFails(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dir + "/a.go"); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	if err := s.Redo(c); err == nil {
		t.Error("Redo = nil, want an error: a deletion is no Write")
	}
	if got := gittest.Read(t, dir, "a.go"); got != "package a\n" {
		t.Errorf("a.go = %q, want it as put back", got)
	}
}

// Redo reads the tree after the call, never the store's index: with that
// tree gone it fails and leaves the put-back content (roborev 1630).
func TestRedoWithABadTreeAfterFails(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n\n// by bash\n"})
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}
	c.After = "0000000000000000000000000000000000000001"

	if err := s.Redo(c); err == nil {
		t.Error("Redo = nil, want an error: the tree after is gone")
	}
	if got := gittest.Read(t, dir, "a.go"); got != "package a\n" {
		t.Errorf("a.go = %q, want it as put back", got)
	}
}

// Outside a repo there is nothing to snapshot: an error that says what
// git said.
func TestSnapshotOutsideARepoFails(t *testing.T) {
	s := store(t, t.TempDir())

	err := s.Snapshot("call-1")

	if err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("snapshot outside a repo: error %v, want git's not a git repository", err)
	}
}

// A store dir that can't be made is an error.
func TestSnapshotWithoutAStoreDirFails(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	file := filepath.Join(t.TempDir(), "file")
	gittest.Write(t, filepath.Dir(file), map[string]string{"file": "x"})
	s := Store{Root: dir, Dir: filepath.Join(file, "store")}

	if err := s.Snapshot("call-1"); err == nil {
		t.Error("snapshot into a store below a file: no error")
	}
}

// The bracket keeps its index and objects to itself: the agent's index
// and object store are the same before and after a whole bracket.
func TestTheAgentsIndexAndObjectsStayUnchanged(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	gittest.Write(t, dir, map[string]string{"b.go": "package a\n// untracked\n"})
	index := func() string { return gittest.Read(t, dir, ".git/index") }
	objects := func() []string {
		var all []string
		_ = filepath.WalkDir(filepath.Join(dir, ".git", "objects"), func(p string, d os.DirEntry, err error) error {
			all = append(all, p)
			return err
		})
		slices.Sort(all)
		return all
	}
	wasIndex, wasObjects := index(), objects()
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	if index() != wasIndex {
		t.Error("the agent's index changed")
	}
	if got := objects(); !slices.Equal(got, wasObjects) {
		t.Errorf("the agent's objects changed: %v, want %v", got, wasObjects)
	}
}

// Two WithBase calls in one process at once (the corpus runs scenarios in
// parallel): each f sees its own store's objects as git's alternates for
// as long as it runs, also once the other call is done (#1545, CI of #1568).
func TestWithBaseCallsAtOnceKeepEachOnesAlternates(t *testing.T) {
	type call struct {
		s      Store
		before string
	}
	newCall := func() call {
		dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
		s := store(t, dir)
		if err := s.Snapshot("call-1"); err != nil {
			t.Fatal(err)
		}
		c, err := s.Compare("call-1", gittest.IsGo)
		if err != nil {
			t.Fatal(err)
		}
		return call{s, c.Before}
	}
	a, b := newCall(), newCall()
	t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", "")
	_ = os.Unsetenv("GIT_ALTERNATE_OBJECT_DIRECTORIES")

	aIn, release, aDone, bIn, bDone := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var bSaw string
	var aErr error
	go func() {
		defer close(aDone)
		aErr = a.s.WithBase(a.before, func(string) { close(aIn); <-release })
	}()
	select {
	case <-aIn:
	case <-aDone: // f never ran
		t.Fatal(aErr)
	}
	go func() {
		defer close(bDone)
		_ = b.s.WithBase(b.before, func(string) {
			close(bIn)
			<-aDone
			bSaw = os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES")
		})
	}()
	// Without one call after the other, b's f is in while a's runs.
	select {
	case <-bIn:
	case <-time.After(time.Second):
	}
	close(release)
	<-bDone

	if want := filepath.Join(b.s.Dir, "objects"); bSaw != want {
		t.Errorf("b's f saw GIT_ALTERNATE_OBJECT_DIRECTORIES %q after a's call ended, want %q", bSaw, want)
	}
}

// A tree the store doesn't hold makes no base, and f doesn't run.
func TestWithBaseOfABadTreeFails(t *testing.T) {
	s := store(t, gittest.Repo(t, map[string]string{"a.go": "package a\n"}))
	ran := false

	err := s.WithBase(strings.Repeat("0", 40), func(string) { ran = true })

	if err == nil || ran {
		t.Errorf("WithBase = %v, f ran %v; want an error and no run", err, ran)
	}
}

// Alternates set before WithBase are set again after it.
func TestWithBaseRestoresAlternatesSetBefore(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	set := t.TempDir()
	t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", set)

	if err := s.WithBase(c.Before, func(string) {}); err != nil {
		t.Fatal(err)
	}

	if got := os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); got != set {
		t.Errorf("GIT_ALTERNATE_OBJECT_DIRECTORIES %q after, want the one set before", got)
	}
}

// A call's trees, read by the repo's own git (#1469): while f runs, the
// tree before is base, a commit of it, and git in the repo reads base and
// the tree after; then the env is as it was, and the repo's index and
// objects stay unchanged.
func TestWithBaseShowsTheCallsTreesToTheRepo(t *testing.T) {
	dir := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	index := func() string { return gittest.Read(t, dir, ".git/index") }
	objects := func() []string {
		var all []string
		_ = filepath.WalkDir(filepath.Join(dir, ".git", "objects"), func(p string, d os.DirEntry, err error) error {
			all = append(all, p)
			return err
		})
		slices.Sort(all)
		return all
	}
	wasIndex, wasObjects := index(), objects()
	wasEnv, wasSet := os.LookupEnv("GIT_ALTERNATE_OBJECT_DIRECTORIES")
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gittest.Write(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})
	c, err := s.Compare("call-1", gittest.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	var baseTree, after string

	err = s.WithBase(c.Before, func(base string) {
		baseTree = strings.TrimSpace(gittest.GitIn(t, dir, "rev-parse", base+"^{tree}"))
		after = gittest.GitIn(t, dir, "show", c.After+":a.go")
	})

	if err != nil {
		t.Fatal(err)
	}
	if baseTree != c.Before {
		t.Errorf("base's tree %s, want the tree before %s", baseTree, c.Before)
	}
	if after != "package a\n// by bash\n" {
		t.Errorf("a.go in the tree after: %q", after)
	}
	if env, set := os.LookupEnv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); env != wasEnv || set != wasSet {
		t.Errorf("GIT_ALTERNATE_OBJECT_DIRECTORIES %q (set %v) after, want %q (set %v)", env, set, wasEnv, wasSet)
	}
	if index() != wasIndex {
		t.Error("the agent's index changed")
	}
	if got := objects(); !slices.Equal(got, wasObjects) {
		t.Errorf("the agent's objects changed: %v, want %v", got, wasObjects)
	}
}

// store is a bracket of the work tree at root, with a store dir that is
// not there yet.
func store(t *testing.T, root string) Store {
	return Store{Root: root, Dir: filepath.Join(t.TempDir(), "store")}
}
