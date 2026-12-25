package testedit

import (
	"errors"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// givenDiff is toy with diff as its answer for every edit of a test file.
type givenDiff struct {
	toy.Toy
	diff lang.TestFileDiff
}

func (g givenDiff) TestFileDiff(_, _ []byte) (lang.TestFileDiff, error) { return g.diff, nil }

// reclassifiedDiff is givenDiff whose files are of a package that only
// tests import (#629).
type reclassifiedDiff struct{ givenDiff }

func (reclassifiedDiff) Reclassified(string) bool { return true }

// The tests an edit changed since the last green are those of the adapter's
// diff and those its helpers and declarations reach (#1582): nil is all of
// the package's, empty is none (#1158).
func TestEditedTestsSince(t *testing.T) {
	t.Parallel()
	const helpers = "check() {\n\t[ \"$1\" = \"$want\" ]\n}\n"
	cov := lang.CoverageMap{Packages: map[string]string{"calc": "."}, Units: []lang.Unit{
		{Package: "calc", Test: "test_add", Ran: []lang.Block{{File: "a_test.toy", From: 8, To: 8}}},
		{Package: "calc", Test: "test_sub", Ran: []lang.Block{{File: "help_test.toy", From: 2, To: 2}}},
	}}
	held := func(string) (map[string][]byte, error) {
		return map[string][]byte{"help_test.toy": []byte(helpers)}, nil
	}
	gone := func(string) (map[string][]byte, error) { return nil, errors.New("no content") }
	decls := lang.TestFileDiff{Decls: []string{"want"}}
	mul := lang.TestFileDiff{Funcs: []lang.FuncChange{{Name: "test_mul", Test: true, Change: lang.Changed, From: 1, To: 3}, {Name: "test_idle", Test: true, From: 4, To: 6}}}
	for _, c := range []struct {
		name  string
		l     lang.Language
		files func(string) (map[string][]byte, error)
		want  []string
	}{
		{"nothing changed", givenDiff{}, held, []string{}},
		{"a test changed", givenDiff{diff: mul}, held, []string{"test_mul"}},
		{"a helper changed", givenDiff{diff: lang.TestFileDiff{Funcs: []lang.FuncChange{{Name: "eq", Change: lang.Changed, From: 7, To: 9}}}}, held, []string{"test_add"}},
		{"a variable changed", givenDiff{diff: decls}, held, []string{"test_sub"}},
		{"a variable changed, the test files unknown", givenDiff{diff: decls}, gone, nil},
		{"the whole file changed", givenDiff{diff: lang.TestFileDiff{Whole: true}}, held, nil},
		{"a type of a test package changed", reclassifiedDiff{givenDiff{diff: decls}}, held, nil},
		{"a test of a test package changed", reclassifiedDiff{givenDiff{diff: mul}}, held, []string{"test_mul"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			pkg, tests := EditedTestsSince(cov, "a_test.toy", c.l, []byte("old"), "new", c.files)

			if pkg != "calc" || !slices.Equal(tests, c.want) || (tests == nil) != (c.want == nil) {
				t.Errorf("got %s %#v, want calc and %#v", pkg, tests, c.want)
			}
		})
	}
}
