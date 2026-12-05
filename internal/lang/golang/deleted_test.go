package golang

import (
	"maps"
	"strings"
	"testing"
)

// An edit is a deletion when the lines of the new file, as Go's tokens,
// are a subsequence of the old file's; the deleted lines are the old
// file's lines with tokens that are not in it (#1000). A changed token or
// a renamed identifier is no deletion.
func TestDeleted(t *testing.T) {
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
		lines map[int]bool
		ok    bool
	}{
		"a deleted statement":  {strings.Replace(old, "\tlog(sum)\n", "", 1), map[int]bool{13: true}, true},
		"a deleted function":   {strings.Replace(old, "\nfunc log(n int) {}\n", "", 1), map[int]bool{17: true}, true},
		"a deleted field":      {strings.Replace(old, "\tName  string\n", "", 1), map[int]bool{4: true}, true},
		"a changed token":      {strings.Replace(old, "sum += it.Price", "sum -= it.Price", 1), nil, false},
		"a renamed identifier": {strings.ReplaceAll(old, "sum", "total"), nil, false},
		"an added comment changes no token": {strings.Replace(old, "\tlog(sum)\n", "\tlog(sum) // logged\n", 1), map[int]bool{}, true},
	} {
		t.Run(name, func(t *testing.T) {
			lines, ok := Go{}.Deleted([]byte(old), []byte(tc.new))

			if ok != tc.ok || !maps.Equal(lines, tc.lines) {
				t.Errorf("got %v, %v; want %v, %v", lines, ok, tc.lines, tc.ok)
			}
		})
	}
}
