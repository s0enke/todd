package toy

import (
	"maps"
	"strings"
	"testing"
)

// An edit is a deletion when the lines of the new file, as words, are a
// subsequence of the old file's; the deleted lines are the old file's
// lines with words that are not in it (#1000). Whitespace is no word.
func TestDeleted(t *testing.T) {
	const old = "total() {\n\tsum=0\n\tlog $sum\n\techo $sum\n}\n\nlog() {\n\t:\n}\n"
	for name, tc := range map[string]struct {
		new   string
		lines map[int]bool
		ok    bool
	}{
		"a deleted statement": {strings.Replace(old, "\tlog $sum\n", "", 1), map[int]bool{3: true}, true},
		"a deleted function":  {strings.Replace(old, "\nlog() {\n\t:\n}\n", "", 1), map[int]bool{7: true, 8: true, 9: true}, true},
		"a changed word":      {strings.Replace(old, "sum=0", "sum=1", 1), nil, false},
		"a new indentation":   {strings.Replace(old, "\techo", "  echo", 1), map[int]bool{}, true},
	} {
		t.Run(name, func(t *testing.T) {
			lines, ok := Toy{}.Deleted([]byte(old), []byte(tc.new))

			if ok != tc.ok || !maps.Equal(lines, tc.lines) {
				t.Errorf("got %v, %v; want %v, %v", lines, ok, tc.lines, tc.ok)
			}
		})
	}
}
