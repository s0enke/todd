package bracket

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// record is a fake last green: files' contents there, and the files on
// disk now that differ from it.
type record struct {
	files   map[string]string
	changed []string
}

func (r record) File(root, file string) ([]byte, error) { return r.FileBy(nil, root, file) }

func (r record) FileBy(_ vcs.VCS, _, file string) ([]byte, error) {
	content, ok := r.files[file]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(content), nil
}

func (r record) ChangedBy(vcs.VCS, string) []string { return r.changed }

// tree is a fake tree before the call.
func tree(files map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		content, ok := files[path]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return []byte(content), nil
	}
}

var editsTest = vcs.Call{Changes: []vcs.Change{{Path: "a_test.go", Status: vcs.Modified}}}

// A call that changed no code stays, whatever the tree was.
func TestJudgeKeepsACallWithoutCodeChanges(t *testing.T) {
	red := record{files: map[string]string{"a.go": "green"}, changed: []string{"a.go"}}

	if got := Judge(git.Adapter{}, vcs.Call{}, red, "/p", fixture.IsGo, tree(nil)); got != "" {
		t.Errorf("Judge = %q, want it kept", got)
	}
}

// On a tree that differed from the last green before the call, the call's
// code changes go back, named, with Edit/Write as the way.
func TestJudgePutsBackOnATreeThatIsntGreen(t *testing.T) {
	last := record{files: map[string]string{"a.go": "green", "a_test.go": "green"}, changed: []string{"a.go", "a_test.go"}}
	before := tree(map[string]string{"a.go": "red", "a_test.go": "green"})
	two := vcs.Call{Changes: []vcs.Change{{Path: "a_test.go", Status: vcs.Modified}, {Path: "b_test.go", Status: vcs.Added}}}

	got := Judge(git.Adapter{}, two, last, "/p", fixture.IsGo, before)

	for _, want := range []string{"a_test.go", "b_test.go", "Edit/Write"} {
		if !strings.Contains(got, want) {
			t.Errorf("Judge = %q, want it to name %s", got, want)
		}
	}
}

// The call's own change to a file is no difference before it: a file it
// changed was the last green's before it, on an otherwise green tree.
func TestJudgeKeepsAChangeOnAGreenTree(t *testing.T) {
	last := record{files: map[string]string{"a.go": "green", "a_test.go": "green"}, changed: []string{"a_test.go", "README.md"}}
	before := tree(map[string]string{"a.go": "green", "a_test.go": "green"})

	if got := Judge(git.Adapter{}, editsTest, last, "/p", fixture.IsGo, before); got != "" {
		t.Errorf("Judge = %q, want it kept: the tree was green before the call", got)
	}
}

// A file the call changed that differed from the last green before it
// makes the tree not green.
func TestJudgePutsBackWhenTheChangedFileWasntGreen(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}, changed: []string{"a_test.go"}}
	before := tree(map[string]string{"a_test.go": "red"})

	if got := Judge(git.Adapter{}, editsTest, last, "/p", fixture.IsGo, before); !strings.Contains(got, "a_test.go") {
		t.Errorf("Judge = %q, want a_test.go put back", got)
	}
}

// A file the call added that was not at the last green: the tree before
// was green without it.
func TestJudgeKeepsAnAddedFileOnAGreenTree(t *testing.T) {
	last := record{files: map[string]string{"a.go": "green"}, changed: []string{"b_test.go"}}
	adds := vcs.Call{Changes: []vcs.Change{{Path: "b_test.go", Status: vcs.Added}}}

	if got := Judge(git.Adapter{}, adds, last, "/p", fixture.IsGo, tree(map[string]string{"a.go": "green"})); got != "" {
		t.Errorf("Judge = %q, want it kept", got)
	}
}

// Without a last green there is nothing to judge against: put back, with
// the first green step through Edit/Write as the way.
func TestJudgePutsBackWithoutALastGreen(t *testing.T) {
	got := Judge(git.Adapter{}, editsTest, nil, "/p", fixture.IsGo, tree(nil))

	if !strings.Contains(got, "a_test.go") || !strings.Contains(got, "no last green") {
		t.Errorf("Judge = %q, want a_test.go put back for want of a last green", got)
	}
}

// A call that moved a ref (a commit, a stash) stays: a put-back of files
// would undo half of git's change.
func TestJudgeKeepsACallThatMovedARef(t *testing.T) {
	moved := editsTest
	moved.RefsMoved = true

	if got := Judge(git.Adapter{}, moved, nil, "/p", fixture.IsGo, tree(nil)); got != "" {
		t.Errorf("Judge = %q, want it kept", got)
	}
}
