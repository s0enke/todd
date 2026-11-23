package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// panics is toy with every run parsed as a panic.
type panics struct{ toy.Toy }

func (panics) Parse([]byte) (lang.Result, string) { return lang.Amber, "panic" }

// A row with Same passes when what was parsed equals Want, or when Same
// holds for the two, in that order; otherwise it fails.
func TestCheckSame(t *testing.T) {
	panicForCompile := func(got, want string) bool { return got == "amber/panic" && want == "amber/compile-error" }
	files := map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}
	for _, tc := range []struct {
		name string
		want string
		ok   bool
	}{
		{"same", "amber/compile-error", true},
		{"equal", "amber/panic", true},
		{"not same", "red", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			r := Row{Name: "s/step1", Want: tc.want, Files: files, Same: panicForCompile}

			err := r.Check(panics{}, t.TempDir(), nil)

			if (err == nil) != tc.ok {
				t.Errorf("got %v, want ok %v", err, tc.ok)
			}
		})
	}
}
