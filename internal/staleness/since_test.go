package staleness

import (
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// notesParses is toy that notes the content of each file that it parses.
type notesParses struct {
	toy.Toy
	parsed *[]string
}

func (n notesParses) Shape(src []byte) (lang.Shape, error) {
	*n.parsed = append(*n.parsed, string(src))
	return n.Toy.Shape(src)
}

// ScanSince gives the tree that Scan gives if only tests differ from the tree
// was, and parses only the test files that are new or changed. For each other
// difference it is unsure (#2361).
func TestScanSince(t *testing.T) {
	const (
		helper = "two() {\n\techo 2\n}\n"
		one    = "test_one() {\n\t:\n}\n"
		more   = "test_more() {\n\t:\n}\n"
		broken = "test_one() {\n"
	)
	for _, tc := range []struct {
		name   string
		edit   func(t *testing.T, at func(string) string)
		ok     bool
		parsed []string
	}{
		{"no difference", func(*testing.T, func(string) string) {}, true, nil},
		{"a new test", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("a_test.toy"), helper+one+more) }, true, []string{helper + one + more}},
		{"a test gone", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("a_test.toy"), helper) }, true, []string{helper}},
		{"a new test file", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("new_test.toy"), more) }, true, []string{more}},
		{"a changed production file", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("calc.toy"), "") }, false, nil},
		{"a new production file", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("new.toy"), "") }, false, nil},
		{"a changed data file", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("data.txt"), "2") }, false, nil},
		{"a test file gone", func(t *testing.T, at func(string) string) { remove(t, at("a_test.toy")) }, false, nil},
		{"a data file gone", func(t *testing.T, at func(string) string) { remove(t, at("data.txt")) }, false, nil},
		{"a changed link", func(t *testing.T, at func(string) string) {
			remove(t, at("link"))
			link(t, "calc.toy", at("link"))
		}, false, nil},
		{"a test file that is a link now", func(t *testing.T, at func(string) string) {
			remove(t, at("a_test.toy"))
			link(t, "calc.toy", at("a_test.toy"))
		}, false, nil},
		{"changed code outside the tests", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("a_test.toy"), one) }, false, []string{one}},
		{"a new test file that does not parse", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("new_test.toy"), broken) }, false, nil},
		{"a test file that did not parse", func(t *testing.T, at func(string) string) { fixture.WriteFile(t, at("broken_test.toy"), one) }, false, []string{one}},
		{"a test file that todd cannot read", func(t *testing.T, at func(string) string) {
			t.Chdir(at(""))                            // the path of a socket has a short limit
			l, err := net.Listen("unix", "s_test.toy") // root, as in Docker, cannot read it either
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = l.Close() })
		}, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			at := func(name string) string { return filepath.Join(root, name) }
			for name, content := range map[string]string{
				"calc.toy": "add() {\n\t:\n}\n", "data.txt": "1", "a_test.toy": helper + one, "broken_test.toy": broken,
			} {
				fixture.WriteFile(t, at(name), content)
			}
			link(t, "data.txt", at("link"))
			vcs := vcstest.Memory{T: t, Top: root}
			was, err := Scan(vcs, root, toy.Toy{})
			if err != nil {
				t.Fatal(err)
			}
			was.Environment, was.Children, was.Bindings = "env", false, lang.Bindings{}
			tests := len(was.Tests)
			tc.edit(t, at)
			var parsed []string

			now, ok := ScanSince(vcs, root, notesParses{parsed: &parsed}, was)

			if ok != tc.ok || !slices.Equal(parsed, tc.parsed) {
				t.Errorf("ok %v, parsed %q; want %v, %q", ok, parsed, tc.ok, tc.parsed)
			}
			if len(was.Tests) != tests {
				t.Errorf("the tree was has the test files %v now", was.Tests)
			}
			want, _ := Scan(vcs, root, toy.Toy{})
			want.Environment = "env"
			if tc.ok && !reflect.DeepEqual(now, want) {
				t.Errorf("tree %+v, want that of Scan %+v", now, want)
			}
		})
	}
}

// A tree without test files is one that ScanSince can compare too.
func TestScanSinceATreeWithoutTests(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), "test_one() {\n\t:\n}\n")

	now, ok := ScanSince(vcstest.Memory{T: t, Top: root}, root, toy.Toy{}, covermap.Tree{})

	if !ok || len(now.Tests["a_test.toy"].Tests) != 1 {
		t.Errorf("ok %v, tests %v; want the test of a_test.toy", ok, now.Tests)
	}
}

func remove(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}
