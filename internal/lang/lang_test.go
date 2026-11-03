package lang

import "testing"

// A result's name is what `todd result` prints and a deny reason starts
// with ("amber/compile-error").
func TestResultString(t *testing.T) {
	for r, want := range map[Result]string{Green: "green", Red: "red", Amber: "amber"} {
		if got := r.String(); got != want {
			t.Errorf("Result(%d): got %q, want %q", int(r), got, want)
		}
	}
}
