package staleness

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// No package has to run as a whole if the staleness rules name only tests
// (#2361). A package to run whole says no, and so does a map that has to be
// built again: one of another kind of tree, or one with a changed file that a
// copy may run unseen, whose lines only the adapter can judge.
func TestRunsNoneWhole(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		change func(was *covermap.Taken, now *covermap.Tree)
		want   bool
	}{
		{"nothing changed", func(*covermap.Taken, *covermap.Tree) {}, true},
		{"a changed test and a new one", func(_ *covermap.Taken, now *covermap.Tree) {
			now.Files["calc_test.go"] = "t2"
			now.Tests["calc_test.go"] = covermap.TestFile{NonTests: "n1", Tests: map[string]string{"TestAdd": "ta2", "TestSub": "ts1", "TestMul": "tm1"}}
		}, true},
		{"a test gone", func(_ *covermap.Taken, now *covermap.Tree) {
			now.Files["calc_test.go"] = "t2"
			now.Tests["calc_test.go"] = covermap.TestFile{NonTests: "n1", Tests: map[string]string{"TestAdd": "ta1"}}
		}, true},
		{"a new test file that adds only a test", func(_ *covermap.Taken, now *covermap.Tree) {
			now.Files["mul_test.go"] = "m1"
			now.Tests["mul_test.go"] = covermap.TestFile{Tests: map[string]string{"TestMul": "tm1"}, Decls: []lang.Decl{{Source: "package calc", Addable: true}}}
		}, true},
		{"a new test file without declarations", func(_ *covermap.Taken, now *covermap.Tree) {
			now.Files["mul_test.go"] = "m1"
			now.Tests["mul_test.go"] = covermap.TestFile{Tests: map[string]string{"TestMul": "tm1"}}
		}, false},
		{"a map of another kind of tree", func(_ *covermap.Taken, now *covermap.Tree) {
			now.Children = true
		}, false},
		{"a changed file that a copy may run unseen", func(was *covermap.Taken, now *covermap.Tree) {
			was.Map.Unseen = []string{"README"}
			now.Files["README"] = "r2"
		}, false},
	} {
		was, now := keptOfCalc(), keptOfCalc().Tree
		c.change(&was, &now)
		if got := RunsNoneWhole(was, now, root); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
