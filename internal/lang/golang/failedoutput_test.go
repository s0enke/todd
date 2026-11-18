package golang

import (
	"reflect"
	"testing"
)

// A failed test, data set or package has its output lines, in order, keyed
// by package and name like UnitResults (#802); a passed one, or one with no
// result, has none.
func TestFailedOutput(t *testing.T) {
	stdout := `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"=== RUN   TestAdd\n"}
{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Test":"TestSub/neg","Output":"=== RUN   TestSub/neg\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestSub/neg","Output":"    calc_test.go:9: got 2, want 1\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestSub","Output":"--- FAIL: TestSub (0.00s)\n"}
{"Action":"fail","Package":"example.com/calc","Test":"TestSub/neg"}
{"Action":"fail","Package":"example.com/calc","Test":"TestSub"}
{"Action":"output","Package":"example.com/calc","Output":"FAIL\texample.com/calc\t0.01s\n"}
{"Action":"fail","Package":"example.com/calc"}
{"Action":"output","Package":"example.com/calc/slow","Test":"TestSlow","Output":"panic: test timed out after 1s\n"}
not an event
`
	got := Go{}.FailedOutput([]byte(stdout))

	want := map[[2]string][]string{
		{"example.com/calc", "TestSub/neg"}: {"=== RUN   TestSub/neg", "    calc_test.go:9: got 2, want 1"},
		{"example.com/calc", "TestSub"}:     {"--- FAIL: TestSub (0.00s)"},
		{"example.com/calc", ""}:            {"FAIL\texample.com/calc\t0.01s"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
