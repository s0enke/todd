package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The code outside functions is not that of the last green, and the edit
// leaves it alone: a declaration there that now uses another package is not
// back (#2232). With the code of the last green it is back, as a helper is
// (Q117).
func TestReboundBesideOfADeclaration(t *testing.T) {
	const (
		good = ". ./good.toy\n"
		bad  = ". ./bad.toy\n"
		a    = "test_a() {\nassert 1\n}\n"
		file = "calc_test.toy"
	)
	of := func(path string) lang.Bindings {
		return lang.Bindings{file: {"limit": {{Name: "x.F", Path: path}}}}
	}
	for _, tc := range []struct {
		name string
		last string
		was  lang.Bindings
		want bool
	}{
		{"a new declaration uses another package", good + a, of("bad"), true},
		{"a new declaration uses the same package", good + a, of("good"), false},
		{"the declaration is that of the last green", good + "limit=1\n" + a, of("bad"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReboundBeside(importing{}, file, []byte(tc.last), []byte(bad+"limit=1\n"+a), []byte(good+"limit=1\n"+a), func() (lang.Bindings, lang.Bindings, error) {
				return tc.was, of("good"), nil
			})
			if got != tc.want || err != nil {
				t.Errorf("got %v and the error %v, want %v", got, err, tc.want)
			}
		})
	}
}
