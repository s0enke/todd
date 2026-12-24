package lang

import (
	"errors"
	"maps"
	"slices"
	"testing"
)

// The questions a caller asks of a test file's diff (#1582): the tests that
// are not the same, the old lines of the helpers that are not, and the
// changed declarations. A diff that is Whole changes each test.
func TestTestFileDiffAnswers(t *testing.T) {
	t.Parallel()
	mixed := TestFileDiff{
		Funcs: []FuncChange{
			{Name: "TestSame", Test: true, Change: Same, From: 1, To: 2},
			{Name: "TestAdded", Test: true, Change: Added},
			{Name: "TestChanged", Test: true, Change: Changed, From: 3, To: 4},
			{Name: "TestDeleted", Test: true, Change: Deleted, From: 5, To: 6},
			{Name: "same", Change: Same, From: 7, To: 8},
			{Name: "added", Change: Added},
			{Name: "changed", Change: Changed, From: 9, To: 10},
			{Name: "deleted", Change: Deleted, From: 12, To: 12},
		},
		Decls: []string{"limit"},
	}
	for _, tc := range []struct {
		name  string
		diff  TestFileDiff
		tests []string
		all   bool
		lines []int
		decls []string
	}{
		{"nothing changed", TestFileDiff{Funcs: []FuncChange{{Name: "TestSame", Test: true}}}, nil, false, nil, nil},
		{"each kind of change", mixed, []string{"TestAdded", "TestChanged", "TestDeleted"}, false, []int{9, 10, 12}, []string{"limit"}},
		{"the whole file", TestFileDiff{Whole: true}, nil, true, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tests, all := tc.diff.ChangedTests()
			lines := slices.Sorted(maps.Keys(tc.diff.ChangedHelperLines()))
			if !slices.Equal(tests, tc.tests) || all != tc.all || !slices.Equal(lines, tc.lines) || !slices.Equal(tc.diff.ChangedDecls(), tc.decls) {
				t.Errorf("tests %v, all %v, helper lines %v, decls %v; want %v, %v, %v, %v", tests, all, lines, tc.diff.ChangedDecls(), tc.tests, tc.all, tc.lines, tc.decls)
			}
		})
	}
}

// noDiffer is a language that can't diff a test file.
type noDiffer struct{ Language }

// differ is a language that answers with diff and err.
type differ struct {
	Language
	Additive
	diff TestFileDiff
	err  error
}

func (d differ) TestFileDiff(_, _ []byte) (TestFileDiff, error) { return d.diff, d.err }

// DiffTestFile is the adapter's answer. An adapter without the question or
// one that can't read a version changes each test (fails closed, Q128).
func TestDiffTestFile(t *testing.T) {
	t.Parallel()
	one := TestFileDiff{Funcs: []FuncChange{{Name: "TestA", Test: true, Change: Changed}}}
	for _, tc := range []struct {
		name  string
		l     Language
		tests []string
		all   bool
	}{
		{"the adapter's diff", differ{diff: one}, []string{"TestA"}, false},
		{"an adapter that can't read a version", differ{diff: one, err: errors.New("does not parse")}, nil, true},
		{"an adapter without the question", noDiffer{}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tests, all := DiffTestFile(tc.l, nil, nil).ChangedTests()
			if !slices.Equal(tests, tc.tests) || all != tc.all {
				t.Errorf("got %v, all %v; want %v, %v", tests, all, tc.tests, tc.all)
			}
		})
	}
}
