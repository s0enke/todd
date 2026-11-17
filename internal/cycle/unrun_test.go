package cycle

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A changed statement no unit ran needs no mutant to tell (#260); one in an
// embedded file may run as a copy coverage cannot see.
func TestUnrun(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	ranAdd := []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}}
	for _, c := range []struct {
		name     string
		lines    map[string]map[int]bool
		embedded []string
		want     []string
	}{
		{"ran", map[string]map[int]bool{"calc.toy": {2: true}}, nil, nil},
		{"not run", map[string]map[int]bool{"calc.toy": {2: true, 5: true}}, nil, []string{"calc.toy:5"}},
		{"embedded", map[string]map[int]bool{"calc.toy": {5: true}}, []string{"calc.toy"}, nil},
		{"files in order", map[string]map[int]bool{"b.toy": {5: true}, "calc.toy": {5: true}, "a.toy": {5: true}}, nil, []string{"a.toy:5", "b.toy:5", "calc.toy:5"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for range 20 { // map order is random
				got := Unrun(toy.Toy{}, Scope{Lines: c.lines}, lang.CoverageMap{Units: ranAdd, Embedded: c.embedded}, map[string]string{"a.toy": calc, "b.toy": calc, "calc.toy": calc})
				if !slices.Equal(got, c.want) {
					t.Fatalf("got %q, want %q", got, c.want)
				}
			}
		})
	}
}
