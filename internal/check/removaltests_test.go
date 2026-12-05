package check

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// testDeleter is an adapter with canned answers for a test file edit: its
// deletion check, what the edit changes beside the tests, and the old
// file's functions.
type testDeleter struct {
	lang.Language
	lines map[int]bool
	ok    bool
	edit  lang.TestFileEdit
	err   error
}

func (d testDeleter) Deleted(old, new []byte) (map[int]bool, bool) { return d.lines, d.ok }

func (d testDeleter) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) { return d.edit, d.err }

func (d testDeleter) Mentions(map[string][]byte, []string) ([]string, map[string]map[int]bool, bool, error) {
	return nil, nil, false, nil
}

func (d testDeleter) Shape([]byte) (lang.Shape, error) {
	return lang.Shape{Funcs: map[string]lang.Func{
		"TestGone": {From: 5, To: 9},
		"TestKept": {From: 11, To: 15},
		"helper":   {From: 17, To: 19},
	}}, nil
}

// additiveOnly is testDeleter without its deletion check.
type additiveOnly struct{ lang.Additive }

// deleterOnly is testDeleter without TestFileEdit.
type deleterOnly struct{ lang.Deleter }

// A test edit during a removal (#1001) only deletes, by the adapter's
// tokens; each deleted line in a function is in a broken test, and beside
// the tests it drops only what the removed tests used (an import).
// Anything else, or an adapter that cannot tell, is judged as before.
func TestRemovalTests(t *testing.T) {
	gone := map[int]bool{3: true, 5: true, 6: true, 7: true, 8: true, 9: true} // the import and the test
	broken := map[string]bool{"TestGone": true}
	for name, tc := range map[string]struct {
		l    lang.Language
		want bool
	}{
		"the broken test and its import": {testDeleter{lines: gone, ok: true}, true},
		"no deletion":                    {testDeleter{lines: gone}, false},
		"the first line of a kept test":  {testDeleter{lines: map[int]bool{11: true}, ok: true}, false},
		"the last line of a kept test":   {testDeleter{lines: map[int]bool{15: true}, ok: true}, false},
		"a line of a helper":             {testDeleter{lines: map[int]bool{18: true}, ok: true}, false},
		"a changed helper beside":        {testDeleter{lines: gone, ok: true, edit: lang.TestFileEdit{Helpers: map[int]bool{18: true}}}, false},
		"a changed decl beside":          {testDeleter{lines: gone, ok: true, edit: lang.TestFileEdit{Decls: []string{"box"}}}, false},
		"other code beside":              {testDeleter{lines: gone, ok: true, edit: lang.TestFileEdit{Other: true}}, false},
		"an edit it cannot read":         {testDeleter{lines: gone, ok: true, err: errors.New("parse")}, false},
		"an adapter without Deleter":     {struct {
			additiveOnly
			lang.Language
		}{additiveOnly{testDeleter{}}, testDeleter{}}, false},
		"an adapter without TestFileEdit": {struct {
			deleterOnly
			lang.Language
		}{deleterOnly{testDeleter{lines: gone, ok: true}}, testDeleter{}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := removalTests(tc.l, broken, []byte("old"), []byte("new")); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
