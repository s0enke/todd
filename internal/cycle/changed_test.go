package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Survivors count only on the cycle's changed lines (Q33): every line of a
// new file, the changed lines of a changed one, none elsewhere.
func TestScopeChanged(t *testing.T) {
	s := Scope{Lines: map[string]map[int]bool{
		"calc.go": {4: true, 7: true},
		"new.go":  nil,
	}}
	for _, c := range []struct {
		name string
		m    lang.Mutant
		want bool
	}{
		{"changed line", lang.Mutant{File: "calc.go", Line: 4}, true},
		{"unchanged line of a changed file", lang.Mutant{File: "calc.go", Line: 5}, false},
		{"any line of a new file", lang.Mutant{File: "new.go", Line: 99}, true},
		{"file not changed", lang.Mutant{File: "sub.go", Line: 4}, false},
		{"same file, other spelling", lang.Mutant{File: "./calc.go", Line: 7}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := s.Changed(c.m); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
