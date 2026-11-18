package golang

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A coverage map run gives each unit that failed in it with what it printed
// (#802); a unit that passed gives nothing.
func TestFailedOutputOfAMapRun(t *testing.T) {
	stdout := `{"Units":[{"Package":"example.com/calc","Test":"TestSub","Failed":true,"Output":["=== RUN   TestSub","    calc_test.go:9: got 2, want 1"]},{"Package":"example.com/calc","Test":"TestAdd"}],"Embedded":null,"Packages":{"example.com/calc":"."}}
`
	got := Go{}.FailedOutput([]byte(stdout))

	want := []lang.Failure{{Package: "example.com/calc", Test: "TestSub", Lines: []string{"=== RUN   TestSub", "    calc_test.go:9: got 2, want 1"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
