package base

import (
	"reflect"
	"testing"
)

// A git cat-file --batch output cut short gives no blob for the names it
// no longer holds, and no panic (roborev 2077): the record then keeps them
// from disk.
func TestBatchOutCutShort(t *testing.T) {
	for _, tc := range []struct {
		name string
		out  string
		want map[string]string
	}{
		{"whole", "1 blob 2\nab\n2 blob 1\nc\n", map[string]string{"a": "ab", "b": "c"}},
		{"an empty blob", "1 blob 0\n\n2 blob 1\nc\n", map[string]string{"a": "", "b": "c"}},
		{"in a body", "1 blob 2\nab\n2 blob 5\nc", map[string]string{"a": "ab"}},
		{"before the newline", "1 blob 2\nab", map[string]string{}},
		{"a negative size", "1 blob -1\n", map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := batchOut([]byte(tc.out), []string{"a", "b"}); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
