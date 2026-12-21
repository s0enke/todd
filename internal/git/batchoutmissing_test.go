package git

import (
	"reflect"
	"testing"
)

// A name git has no blob of ("<rev>:./<name> missing") gives none, and the
// names after it still get theirs (#1664).
func TestBatchOutGoesOnAfterAMissingName(t *testing.T) {
	got := batchOut([]byte("HEAD:./a missing\n2 blob 1\nc\n"), []string{"a", "b"})

	if want := map[string]string{"b": "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
