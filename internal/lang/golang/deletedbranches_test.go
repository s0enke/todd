package golang

import (
	"maps"
	"strings"
	"testing"
)

// Unwrapping a branch and deleting the middle or last branch of an
// else-if chain only delete tokens, so they are deletions; deleting the
// first branch changes the next one's line (#1004). gofmt's realignment
// after a deleted field changes no token.
func TestDeletedBranches(t *testing.T) {
	const old = `package p

type T struct {
	A      int
	Longer string
}

func F(a, b, c bool) int {
	n := 0
	if a {
		n = 1
	} else if b {
		n = 2
	} else if c {
		n = 3
	}
	if a {
		n++
	}
	return n
}
`
	for name, tc := range map[string]struct {
		new   string
		lines map[int]bool
		ok    bool
	}{
		"an unwrap":          {strings.Replace(old, "\tif a {\n\t\tn++\n\t}\n", "\tn++\n", 1), map[int]bool{17: true, 19: true}, true},
		"the middle else-if": {strings.Replace(old, "\t} else if b {\n\t\tn = 2\n", "", 1), map[int]bool{12: true, 13: true}, true},
		"the last else-if":   {strings.Replace(old, "\t} else if c {\n\t\tn = 3\n", "", 1), map[int]bool{14: true, 15: true}, true},
		"a realigned field":  {strings.Replace(old, "\tA      int\n\tLonger string\n", "\tA int\n", 1), map[int]bool{5: true}, true},
		"the first branch":   {strings.Replace(old, "\tif a {\n\t\tn = 1\n\t} else if b {\n", "\tif b {\n", 1), nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			lines, ok := Go{}.Deleted([]byte(old), []byte(tc.new))

			if ok != tc.ok || !maps.Equal(lines, tc.lines) {
				t.Errorf("got %v, %v; want %v, %v", lines, ok, tc.lines, tc.ok)
			}
		})
	}
}
