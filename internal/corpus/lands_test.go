package corpus

import "testing"

// Lands is the one home of "an allowed step's change lands": each loop that
// walks a scenario's steps asks it (#1437).
func TestStepLands(t *testing.T) {
	for _, c := range []struct {
		expect string
		want   bool
	}{
		{"allow", true},
		{"deny", false},
		{"", false}, // a commit step: no verdict (#1640)
	} {
		t.Run(c.expect, func(t *testing.T) {
			if got := (Step{Expect: c.expect}).Lands(); got != c.want {
				t.Errorf("Lands() = %v, want %v", got, c.want)
			}
		})
	}
}
