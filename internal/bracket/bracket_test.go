package bracket

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// isGo is the classifier the tests give the bracket: a .go file is code.
func isGo(path string) bool { return strings.HasSuffix(path, ".go") }

// repo is a temp git repo holding files, committed.
func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, files)
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "start")
	return dir
}

// store is a bracket of the work tree at root, with a store dir that is
// not there yet.
func store(t *testing.T, root string) Store {
	return Store{Root: root, Dir: filepath.Join(t.TempDir(), "store")}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The changed code paths between the snapshot before a call and the tree
// after it: modified, added and deleted; a doc's change is no code.
func TestCompareNamesTheChangedCode(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n", "a_test.go": "package a\n", "gone.go": "package a\n", "README.md": "a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a_test.go": "package a\n\n// x\n", "sub/b.go": "package b\n", "README.md": "b\n"})
	if err := os.Remove(filepath.Join(dir, "gone.go")); err != nil {
		t.Fatal(err)
	}

	c, err := s.Compare("call-1", isGo)

	if err != nil {
		t.Fatal(err)
	}
	want := []Change{{Path: "a_test.go", Status: Modified}, {Path: "gone.go", Status: Deleted}, {Path: "sub/b.go", Status: Added}}
	if !reflect.DeepEqual(c.Changes, want) {
		t.Errorf("changes %v, want %v", c.Changes, want)
	}
	if c.RefsMoved {
		t.Error("refs moved, want not: nothing was committed")
	}
}

// A call that changes only docs changes no code.
func TestCompareIgnoresADocsOnlyChange(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n", "README.md": "a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"README.md": "b\n", "notes.txt": "n\n"})

	c, err := s.Compare("call-1", isGo)

	if err != nil || len(c.Changes) != 0 {
		t.Errorf("changes %v (%v), want none", c.Changes, err)
	}
}

// Put back restores the tree before the call: a modified file's content, a
// deleted file, and removes an added one. Content that was uncommitted
// before the call (a dirty file, an untracked file) comes back as it was.
func TestPutBackRestoresTheTreeBeforeTheCall(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n", "a_test.go": "package a\n"})
	write(t, dir, map[string]string{"a.go": "package a\n\n// dirty\n", "new_test.go": "package a\n// untracked\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a.go": "package a\n\n// by bash\n", "added.go": "package a\n"})
	for _, f := range []string{"a_test.go", "new_test.go"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	c, err := s.Compare("call-1", isGo)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]string{"a.go": "package a\n\n// dirty\n", "a_test.go": "package a\n", "new_test.go": "package a\n// untracked\n"} {
		if got := read(t, dir, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "added.go")); !os.IsNotExist(err) {
		t.Errorf("added.go is still there (%v)", err)
	}
}

// Put back touches only the call's code paths: a doc it changed stays.
func TestPutBackLeavesOtherFiles(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n", "README.md": "a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a.go": "package a\n// x\n", "README.md": "b\n"})
	c, err := s.Compare("call-1", isGo)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	if got := read(t, dir, "README.md"); got != "b\n" {
		t.Errorf("README.md = %q, want the call's b", got)
	}
}

// The bracket keeps its index and objects to itself: the agent's index
// and object store are the same before and after a whole bracket.
func TestTheAgentsIndexAndObjectsStayUnchanged(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	write(t, dir, map[string]string{"b.go": "package a\n// untracked\n"})
	index := func() string { return read(t, dir, ".git/index") }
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
	write(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})
	c, err := s.Compare("call-1", isGo)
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

// A file git tracks counts though .gitignore lists it, as git counts it,
// in the first call and in the next.
func TestATrackedIgnoredFileCounts(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n", ".gitignore": "gen.go\n"})
	write(t, dir, map[string]string{"gen.go": "package a\n"})
	gitIn(t, dir, "add", "-f", "gen.go")
	s := store(t, dir)
	for i, content := range []string{"package a\n// one\n", "package a\n// two\n"} {
		id := []string{"call-1", "call-2"}[i]
		if err := s.Snapshot(id); err != nil {
			t.Fatal(err)
		}
		write(t, dir, map[string]string{"gen.go": content})

		c, err := s.Compare(id, isGo)

		want := []Change{{Path: "gen.go", Status: Modified}}
		if err != nil || !reflect.DeepEqual(c.Changes, want) {
			t.Errorf("%s: changes %v (%v), want %v", id, c.Changes, err, want)
		}
	}
}

// A repo with no commit and no index yet brackets too.
func TestAFreshRepo(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	write(t, dir, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a.go": "package a\n// x\n"})

	c, err := s.Compare("call-1", isGo)

	want := []Change{{Path: "a.go", Status: Modified}}
	if err != nil || !reflect.DeepEqual(c.Changes, want) {
		t.Errorf("changes %v (%v), want %v", c.Changes, err, want)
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
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	file := filepath.Join(t.TempDir(), "file")
	write(t, filepath.Dir(file), map[string]string{"file": "x"})
	s := Store{Root: dir, Dir: filepath.Join(file, "store")}

	if err := s.Snapshot("call-1"); err == nil {
		t.Error("snapshot into a store below a file: no error")
	}
}

// A snapshot whose objects are gone can't be compared: an error.
func TestCompareWithTheSnapshotsObjectsGoneFails(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	write(t, dir, map[string]string{"a.go": "package a\n// dirty\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(s.Dir, "objects")); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})

	if c, err := s.Compare("call-1", isGo); err == nil {
		t.Errorf("compare without the snapshot's objects: no error, changes %v", c.Changes)
	}
}

// A checkout that moves only HEAD is a moved ref too.
func TestCompareSaysWhenHEADMoved(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	write(t, dir, map[string]string{"a.go": "package a\n// x\n"})
	gitIn(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "two")
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "checkout", "-q", "--detach", "HEAD~1")

	c, err := s.Compare("call-1", isGo)

	if err != nil || !c.RefsMoved {
		t.Errorf("refs moved = %v (%v), want true: HEAD moved", c.RefsMoved, err)
	}
}

// A compare with no snapshot for the call is an error: todd can't tell
// what the call changed.
func TestCompareWithoutASnapshotFails(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)

	if _, err := s.Compare("never", isGo); err == nil {
		t.Error("compare without a snapshot: no error")
	}
}

// A snapshot is compared once: Compare drops it.
func TestCompareDropsTheSnapshot(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Compare("call-1", isGo); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Compare("call-1", isGo); err == nil {
		t.Error("second compare: no error")
	}
}

// A call that moves a ref (a commit, a stash) is reported: the tree's
// change may be git's, which a put-back of files would undo half.
func TestCompareSaysWhenARefMoved(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a.go": "package a\n// x\n"})
	gitIn(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "stash", "-q")

	c, err := s.Compare("call-1", isGo)

	if err != nil || !c.RefsMoved {
		t.Errorf("refs moved = %v (%v), want true: git stash wrote refs/stash", c.RefsMoved, err)
	}
}

// In a project below the repo's top, paths are relative to the project.
func TestCompareInASubdirIsRelativeToIt(t *testing.T) {
	top := repo(t, map[string]string{"p/a.go": "package a\n", "other/x.go": "package x\n"})
	dir := filepath.Join(top, "p")
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, top, map[string]string{"p/a.go": "package a\n// x\n", "other/x.go": "package x\n// x\n"})

	c, err := s.Compare("call-1", isGo)

	want := []Change{{Path: "a.go", Status: Modified}}
	if err != nil || !reflect.DeepEqual(c.Changes, want) {
		t.Errorf("changes %v (%v), want %v", c.Changes, err, want)
	}
}

// File reads a path as a snapshot's tree holds it: a judge reads the tree
// before the call there.
func TestFileReadsASnapshotsTree(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	write(t, dir, map[string]string{"a.go": "package a\n// dirty\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})
	c, err := s.Compare("call-1", isGo)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.File(c.Before, "a.go")

	if err != nil || string(got) != "package a\n// dirty\n" {
		t.Errorf("File = %q (%v), want the dirty content", got, err)
	}
}

// A tree git can't read is an error of its own, not a path it lacks: a
// judge must not read it as empty.
func TestFileOfABadTreeFails(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})

	_, err := store(t, dir).File("no-such-tree", "a.go")

	if err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("File = %v, want an error other than not-exist", err)
	}
}

// A path the tree lacks (a file the call added) is fs.ErrNotExist, as the
// last green says of a file it lacks, so a judge reads both as empty.
func TestFileOfAPathTheTreeLacksIsNotExist(t *testing.T) {
	dir := repo(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"b.go": "package a\n"})
	c, err := s.Compare("call-1", isGo)
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.File(c.Before, "b.go")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("File = %v, want fs.ErrNotExist", err)
	}
}
