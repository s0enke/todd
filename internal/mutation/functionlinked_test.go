package mutation

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Of a linked folder, only the built production files of the repo itself leave
// the key of the tree (#2069): only their functions are in the key or in the
// answer.
func TestTheFunctionKeyAndAChangedFileOfALinkedFolder(t *testing.T) {
	hit, miss := []string{"hit functions add"}, []string{"miss functions add"}
	const one, two = "extra() {\n\techo 1\n}\n", "extra() {\n\techo 2\n}\n"
	for _, tc := range []struct {
		name, file, was, now string
		built                bool
		want                 []string
	}{
		{"a built file", "lib/more.toy", one, two, true, hit},
		{"a file that is not built", "lib/more.toy", one, two, false, miss},
		{"a vendored file", "vendor/lib/lib.toy", one, two, true, miss},
		{"a test file with a new test", "lib/lib_test.toy", "test_a() {\n\t:\n}\n", "test_a() {\n\t:\n}\ntest_b() {\n\t:\n}\n", true, hit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := inputsCheck{newCallsCheck(t), map[string]string{}}
			r.k = vendoredMapped{r.k.(mapped)}
			if err := os.MkdirAll(filepath.Join(r.root, filepath.Dir(tc.file)), 0o755); err != nil {
				t.Fatal(err)
			}
			r.write(t, tc.file, tc.was)
			r.facts.Calls.Reach["calc"][filepath.Dir(tc.file)] = true
			r.facts.Calls.Built[tc.file] = tc.built
			r.lines(t)
			r.write(t, tc.file, tc.now)
			if got := r.lines(t); !slices.Equal(got, tc.want) {
				t.Errorf("lines %q, want %q", got, tc.want)
			}
		})
	}
}

// A linked file over the tree leaves the key too: an edit of a function that no
// test could call keeps the answer (#2069).
func TestTheFunctionKeyLeavesOutALinkedFileOverTheTree(t *testing.T) {
	r := inputsCheck{newCallsCheck(t), map[string]string{}}
	r.lines(t)
	r.over["lib/lib.toy"] = "used() {\n\techo 1\n}\nunused() {\n\techo 9\n}\n"
	if got, want := r.lines(t), []string{"hit functions add"}; !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

// The function key does not know a mutated function in a file that is not
// built (#2069).
func TestTheFunctionKeyOfAFunctionInAFileThatIsNotBuilt(t *testing.T) {
	r := inputsCheck{newCallsCheck(t), map[string]string{}}
	r.facts.Calls.Built = maps.Clone(r.facts.Calls.Built)
	delete(r.facts.Calls.Built, "calc/calc.toy")
	if got, want := r.lines(t), []string{"functions not used add  function add is in no file", "miss reach add"}; !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}
