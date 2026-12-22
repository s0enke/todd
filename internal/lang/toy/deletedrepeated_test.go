package toy

import (
	"maps"
	"testing"
)

// A line that new repeats is matched to one copy of it in old each time:
// two copies kept are no copy deleted, and two copies in new from one in
// old are no deletion (#1558).
func TestDeletedRepeatedLine(t *testing.T) {
	for name, tc := range map[string]struct {
		old, new string
		lines    map[int]bool
		ok       bool
	}{
		"both copies kept":       {"log $sum\nlog $sum\n", "log $sum\nlog $sum\n", map[int]bool{}, true},
		"one copy made into two": {"log $sum\n", "log $sum\nlog $sum\n", nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			lines, ok := Toy{}.Deleted([]byte(tc.old), []byte(tc.new))

			if ok != tc.ok || !maps.Equal(lines, tc.lines) {
				t.Errorf("got %v, %v; want %v, %v", lines, ok, tc.lines, tc.ok)
			}
		})
	}
}
