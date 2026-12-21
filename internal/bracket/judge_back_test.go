package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// A call on a tree that wasn't green, after which no code file differs
// from the last green (a git restore), stays without a tree check: the
// tree is one todd judged green already (#1493). A non-code file may
// still differ.
func TestJudgeTreeKeepsACallBackAtTheLastGreen(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}, changed: []string{"README.md"}}
	check := &treeCheck{cause: "test-passes"}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a_test.go"), []byte("green"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := JudgeTree(git.Adapter{}, onGreen, last, root, fixture.IsGo, tree(map[string]string{"a_test.go": "red"}), check.check)

	if got != "" || len(check.calls) != 0 {
		t.Errorf("JudgeTree = %q after %d tree checks, want it kept and none", got, len(check.calls))
	}
}

// A call back from a tree that wasn't green that leaves a code file
// different from the last green goes back as before.
func TestJudgeTreePutsBackACallShortOfTheLastGreen(t *testing.T) {
	last := record{files: map[string]string{"a.go": "green", "a_test.go": "green"}, changed: []string{"a.go"}}
	check := &treeCheck{}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a_test.go"), []byte("green"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := JudgeTree(git.Adapter{}, onGreen, last, root, fixture.IsGo, tree(map[string]string{"a.go": "red", "a_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 0 {
		t.Errorf("JudgeTree = %q after %d tree checks, want a put-back and none", got, len(check.calls))
	}
}
