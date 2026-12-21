package contract

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// Go's conversion answer through the real helper (#1443): the lines where
// a value of an asked type becomes an interface, implicitly as a call's
// argument, explicitly, or as a struct's field; none for a type that never
// converts.
func TestConversionsAnswer(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod": "module example.com/s\n\ngo 1.24\n",
		"calc/calc.go": "package calc\n\nimport \"fmt\"\n\n" +
			"type Point struct{ X, Y int }\n" +
			"type Box struct{ Min, Max Point }\n" +
			"type Hidden struct{ N int }\n\n" +
			"func Show(p Point) string { return fmt.Sprint(p) }\n\n" +
			"func Any(p Point) any { return any(p) }\n\n" +
			"func ShowBox(b Box) string { return fmt.Sprint(b) }\n\n" +
			"func Sum(h Hidden) int { return h.N }\n",
	})
	conversions := runner.Conversions(toddignore.VCS, golang.Go{}, runner.ConfigFrom([]string{"GOFLAGS="}), root, nil)
	for _, c := range []struct {
		name string
		line int
		want []lang.Line
	}{
		{"a converted type", 5, []lang.Line{{File: "calc/calc.go", Line: 9}, {File: "calc/calc.go", Line: 11}, {File: "calc/calc.go", Line: 13}}},
		{"a field's type", 6, []lang.Line{{File: "calc/calc.go", Line: 13}}},
		{"a type that never converts", 7, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := conversions([]lang.Line{{File: "calc/calc.go", Line: c.line}})

			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("got %v (%v), want %v", got, err, c.want)
			}
		})
	}
}
