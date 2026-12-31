package golang

import "testing"

// The interface-flip command gets the asked dir and methods on stdin (#1808).
func TestFlipCommandAsksOnStdin(t *testing.T) {
	a := Go{}.FlipCommand("internal/mutation", map[string][]string{"box": {"Greet"}})

	if want := `{"Dir":"internal/mutation","Methods":{"box":["Greet"]}}`; string(a.Stdin) != want {
		t.Errorf("stdin %s, want %s", a.Stdin, want)
	}
}
