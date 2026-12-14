package lang

import "testing"

// A subtest's unit is named by its top-level test, as go test's JSON names
// it with "/" between the levels (#1279); a top-level test is its own.
func TestTopTest(t *testing.T) {
	for test, want := range map[string]string{"TestX": "TestX", "TestX/case": "TestX", "TestX/case/sub": "TestX"} {
		if got := TopTest(test); got != want {
			t.Errorf("TopTest(%q) = %q, want %q", test, got, want)
		}
	}
}
