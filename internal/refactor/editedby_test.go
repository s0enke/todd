package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The last green's units was runs are the edited tests' (Q125, #1267): those
// of pkg named by tests, a subtest by its top test; nil tests: all of pkg's;
// none: no unit (#1158).
func TestEditedBy(t *testing.T) {
	sub := lang.Unit{Package: "p", Test: "TestA/case"}
	other := lang.Unit{Package: "p", Test: "TestB"}
	elsewhere := lang.Unit{Package: "q", Test: "TestA"}
	for _, c := range []struct {
		name  string
		tests []string
		want  [3]bool
	}{
		{"named", []string{"TestA"}, [3]bool{true, false, false}},
		{"all of pkg's", nil, [3]bool{true, true, false}},
		{"none", []string{}, [3]bool{false, false, false}},
	} {
		t.Run(c.name, func(t *testing.T) {
			keep := editedBy("p", c.tests)
			if got := [3]bool{keep(sub), keep(other), keep(elsewhere)}; got != c.want {
				t.Errorf("kept %v; want %v", got, c.want)
			}
		})
	}
}
