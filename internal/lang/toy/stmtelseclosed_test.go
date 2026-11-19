package toy

import (
	"maps"
	"testing"
)

// A fi closes its if: an else after it belongs to no if and maps to
// itself (#782).
func TestStatementLinesElseAfterFi(t *testing.T) {
	got, err := Toy{}.StatementLines([]byte("f() {\n\tif true; then\n\t\t:\n\tfi\n\telse\n}\n"))

	if want := map[int]int{2: 2, 3: 3, 4: 4, 5: 5}; err != nil || !maps.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
