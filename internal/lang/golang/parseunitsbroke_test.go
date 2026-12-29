package golang

import (
	"encoding/json"
	"testing"
)

// A failed unit of the coverage map's run says why it broke if no check of
// its test failed (#2096). The output of a panic and of a timeout tells it, as
// in the plain run, also if go says that the test failed. Without such output
// it is a failure outside of the tests, which the units helper tells.
func TestParseUnitsTellsWhyAUnitBroke(t *testing.T) {
	for name, c := range map[string]struct {
		failed, outside bool
		output          []string
		want            string
	}{
		"a panic":                       {true, false, []string{"=== RUN   TestA", "--- FAIL: TestA (0.00s)", "panic: boom [recovered]"}, "panic"},
		"a panic in a goroutine":        {true, true, []string{"=== RUN   TestA", "panic: boom"}, "panic"},
		"a timeout":                     {true, true, []string{"=== RUN   TestA", "panic: test timed out after 1s"}, "timeout"},
		"a panic, then a timeout":       {true, true, []string{"panic: boom", "panic: test timed out after 1s"}, "panic"}, // the first counts, as in the plain run
		"a failure outside the tests":   {true, true, []string{"=== RUN   TestA"}, "package-failed"},
		"a failed check":                {true, false, []string{"=== RUN   TestA", "    a_test.go:3: want 1", "--- FAIL: TestA (0.00s)"}, ""},
		"a failed check names a panic":  {true, false, []string{"    a_test.go:3: got panic: boom", "--- FAIL: TestA (0.00s)"}, ""},
		"a pass, of which no output is": {false, false, nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			type unit struct {
				Package, Test   string
				Failed, Outside bool
				Output          []string
			}
			in, err := json.Marshal(map[string][]unit{"Units": {{"example.com/a", "TestA", c.failed, c.outside, c.output}}})
			if err != nil {
				t.Fatal(err)
			}

			m, err := Go{}.ParseUnits(in)

			if err != nil || len(m.Units) != 1 || m.Units[0].Test != "TestA" || m.Units[0].Failed != c.failed || m.Units[0].Broke != c.want {
				t.Errorf("got %+v (%v), want TestA alone, failed %v, broke %q", m.Units, err, c.failed, c.want)
			}
		})
	}
}
