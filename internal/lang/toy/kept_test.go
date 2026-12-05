package toy

import (
	"maps"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Keeper = Toy{}

// An edit that only deletes keeps the other lines with words, each at its
// line in the new file, matched as Deleted matches them (#1026).
func TestKept(t *testing.T) {
	const old = "total() {\n\tsum=0\n\tlog $sum\n\techo $sum\n}\n\nlog() {\n\t:\n}\n"
	for name, tc := range map[string]struct {
		new   string
		lines map[int]int
		ok    bool
	}{
		"a deleted statement": {strings.Replace(old, "\tlog $sum\n", "", 1), map[int]int{1: 1, 2: 2, 4: 3, 5: 4, 7: 6, 8: 7, 9: 8}, true},
		"a deleted function":  {strings.Replace(old, "\nlog() {\n\t:\n}\n", "", 1), map[int]int{1: 1, 2: 2, 3: 3, 4: 4, 5: 5}, true},
		"a deleted blank":     {strings.Replace(old, "}\n\nlog", "}\nlog", 1), map[int]int{1: 1, 2: 2, 3: 3, 4: 4, 5: 5, 7: 6, 8: 7, 9: 8}, true},
		"a changed word":      {strings.Replace(old, "sum=0", "sum=1", 1), nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			lines, ok := Toy{}.Kept([]byte(old), []byte(tc.new))

			if ok != tc.ok || !maps.Equal(lines, tc.lines) {
				t.Errorf("got %v, %v; want %v, %v", lines, ok, tc.lines, tc.ok)
			}
		})
	}
}
