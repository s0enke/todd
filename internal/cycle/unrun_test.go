package cycle

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A changed statement no unit ran needs no mutant to tell (#260); one in an
// embedded file may run as a copy coverage cannot see.
func TestUnrun(t *testing.T) {
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	ranAdd := []lang.Unit{{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}}
	for _, c := range []struct {
		name     string
		lines    map[string]map[int]bool
		embedded []string
		want     []string
	}{
		{"ran", map[string]map[int]bool{"calc.go": {4: true}}, nil, nil},
		{"not run", map[string]map[int]bool{"calc.go": {4: true, 8: true}}, nil, []string{"calc.go:8"}},
		{"embedded", map[string]map[int]bool{"calc.go": {8: true}}, []string{"calc.go"}, nil},
		{"files in order", map[string]map[int]bool{"b.go": {8: true}, "calc.go": {8: true}, "a.go": {8: true}}, nil, []string{"a.go:8", "b.go:8", "calc.go:8"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for range 20 { // map order is random
				got := Unrun(golang.Go{}, Scope{Lines: c.lines}, lang.CoverageMap{Units: ranAdd, Embedded: c.embedded}, map[string]string{"a.go": calc, "b.go": calc, "calc.go": calc})
				if !slices.Equal(got, c.want) {
					t.Fatalf("got %q, want %q", got, c.want)
				}
			}
		})
	}
}
