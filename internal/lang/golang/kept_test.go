package golang

import (
	"maps"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Keeper = Go{}

// An edit that only deletes keeps the other lines with tokens, each at its
// line in the new file, matched as Deleted matches them (#1026). A comment
// has no tokens: a new one only moves the lines below it.
func TestKept(t *testing.T) {
	const old = `package calc

type Item struct {
	Name  string
	Price int
}

func Total(items []Item) int {
	sum := 0
	for _, it := range items {
		sum += it.Price
	}
	log(sum)
	return sum
}

func log(n int) {}
`
	for name, tc := range map[string]struct {
		new   string
		lines map[int]int
		ok    bool
	}{
		"a deleted statement": {strings.Replace(old, "\tlog(sum)\n", "", 1), map[int]int{1: 1, 3: 3, 4: 4, 5: 5, 6: 6, 8: 8, 9: 9, 10: 10, 11: 11, 12: 12, 14: 13, 15: 14, 17: 16}, true},
		"a deleted function":  {strings.Replace(old, "\nfunc log(n int) {}\n", "", 1), map[int]int{1: 1, 3: 3, 4: 4, 5: 5, 6: 6, 8: 8, 9: 9, 10: 10, 11: 11, 12: 12, 13: 13, 14: 14, 15: 15}, true},
		"a new comment":       {strings.Replace(old, "\tsum := 0\n", "\t// start\n\tsum := 0\n", 1), map[int]int{1: 1, 3: 3, 4: 4, 5: 5, 6: 6, 8: 8, 9: 10, 10: 11, 11: 12, 12: 13, 13: 14, 14: 15, 15: 16, 17: 18}, true},
		"a changed token":     {strings.Replace(old, "sum += it.Price", "sum -= it.Price", 1), nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			lines, ok := Go{}.Kept([]byte(old), []byte(tc.new))

			if ok != tc.ok || !maps.Equal(lines, tc.lines) {
				t.Errorf("got %v, %v; want %v, %v", lines, ok, tc.lines, tc.ok)
			}
		})
	}
}
