package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The conversions command gets the asked lines on stdin (#1808).
func TestConversionsCommandAsksOnStdin(t *testing.T) {
	a := Go{}.ConversionsCommand([]lang.Line{{File: "calc/calc.go", Line: 3}})

	if want := `[{"File":"calc/calc.go","Line":3}]`; string(a.Stdin) != want {
		t.Errorf("stdin %s, want %s", a.Stdin, want)
	}
}
