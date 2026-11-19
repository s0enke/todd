package toy

import (
	"maps"
	"testing"
)

// An else is untraced: bash's trace numbers its if, which decides to run
// the else (#782), so the else's line is the if's statement. A one-line if
// opens nothing; a stray fi or else maps to itself.
func TestStatementLinesElse(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      map[int]int
	}{
		{"nested", "sign() {\n\tif [ \"$1\" -lt 0 ]; then\n\t\tif [ \"$1\" -lt -5 ]; then\n\t\t\techo -2\n\t\telse\n\t\t\techo -1\n\t\tfi\n\telse\n\t\techo 1\n\tfi\n}\n",
			map[int]int{2: 2, 3: 3, 4: 4, 5: 3, 6: 6, 7: 7, 8: 2, 9: 9, 10: 10}},
		{"after a one-line if", "sign() {\n\tif [ \"$1\" -lt 0 ]; then\n\t\tif true; then :; fi\n\telse\n\t\techo 1\n\tfi\n}\n",
			map[int]int{2: 2, 3: 3, 4: 2, 5: 5, 6: 6}},
		{"a stray fi and else", "sign() {\n\tfi\n\telse\n}\n", map[int]int{2: 2, 3: 3}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Toy{}.StatementLines([]byte(c.src))

			if err != nil || !maps.Equal(got, c.want) {
				t.Errorf("got %v (%v), want %v", got, err, c.want)
			}
		})
	}
}
