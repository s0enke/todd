package toy

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestFileEdit tells what an edit of a toy test file changes next to its
// tests (#784): the old lines of a helper it changes or removes, the names
// of the variables it changes, removes or adds, and whether it changes
// anything else that runs when the file is sourced. Tests, comments, blank
// lines and new helpers change nothing old tests use.
func TestTestFileEdit(t *testing.T) {
	const old = ". ./calc.toy\neq() {\n\t[ \"$1\" = \"$2\" ]\n}\nslack=0\ntest_add() {\n\teq \"$(add 2 3)\" 5\n}\n"
	for _, c := range []struct {
		name, new string
		helpers   []int
		decls     []string
		other     bool
	}{
		{"a test added", old + "test_sub() {\n\t:\n}\n", nil, nil, false},
		{"a test changed", strings.Replace(old, "$(add 2 3)\" 5", "$(add 1 1)\" 2", 1), nil, nil, false},
		{"a comment and a blank line", "# calc's tests\n\n" + old, nil, nil, false},
		{"a helper added", old + "near() {\n\t:\n}\n", nil, nil, false},
		{"a helper changed", strings.Replace(old, "\t[ \"$1\" = \"$2\" ]\n", "\t:\n", 1), []int{2, 3, 4}, nil, false},
		{"a helper removed", strings.Replace(old, "eq() {\n\t[ \"$1\" = \"$2\" ]\n}\n", "", 1), []int{2, 3, 4}, nil, false},
		{"a variable changed", strings.Replace(old, "slack=0", "slack=100", 1), nil, []string{"slack"}, false},
		{"a variable added", old + "wide=1\n", nil, []string{"wide"}, false},
		{"a variable removed", strings.Replace(old, "slack=0\n", "", 1), nil, []string{"slack"}, false},
		{"a source line changed", strings.Replace(old, "./calc.toy", "./more.toy", 1), nil, nil, true},
		{"a command added", old + "echo hi\n", nil, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := Toy{}.TestFileEdit([]byte(old), []byte(c.new))

			helpers := slices.Sorted(maps.Keys(e.Helpers))
			if err != nil || !slices.Equal(helpers, c.helpers) || !slices.Equal(e.Decls, c.decls) || e.Other != c.other {
				t.Errorf("helpers %v, decls %v, other %v (%v); want %v, %v, %v", helpers, e.Decls, e.Other, err, c.helpers, c.decls, c.other)
			}
		})
	}
}
