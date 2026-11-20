package toy

import (
	"maps"
	"testing"
)

// Bash's trace never numbers a case's pattern lines, its ;; lines or its
// esac (#874): they are no statements, so new code with a case is not
// unrun for them. A pattern line with its statement on it stays; a stray
// ;; or esac maps to itself.
func TestStatementLinesCase(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      map[int]int
	}{
		{"every branch", "kind() {\n\tcase $1 in\n\ta)\n\t\techo first\n\t\t;;\n\t*)\n\t\techo other\n\t\t;;\n\tesac\n}\n",
			map[int]int{2: 2, 4: 4, 7: 7}},
		{"lines ending in )", "count() {\n\tcase $1 in\n\ta)\n\t\tn=$((n + 1))\n\t\t;;\n\tesac\n\tn=$((n + 1))\n}\n",
			map[int]int{2: 2, 4: 4, 7: 7}},
		{"a pattern line's statement, then ;; on a body line", "kind() {\n\tcase $1 in\n\ta) echo first\n\t\tn=$((n + 1))\n\t\techo $n;;\n\t*)\n\t\techo other\n\t\t;;\n\tesac\n}\n",
			map[int]int{2: 2, 3: 3, 4: 4, 5: 5, 7: 7}},
		{"one-line patterns", "kind() {\n\tcase $1 in\n\ta) echo first ;;\n\t*) echo other ;;\n\tesac\n}\n",
			map[int]int{2: 2, 3: 3, 4: 4}},
		{"a stray ;; and esac", "kind() {\n\t;;\n\tesac\n}\n", map[int]int{2: 2, 3: 3}},
		{"a stray ;; after an esac", "kind() {\n\tcase $1 in\n\tesac\n\t;;\n}\n", map[int]int{2: 2, 4: 4}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Toy{}.StatementLines([]byte(c.src))

			if err != nil || !maps.Equal(got, c.want) {
				t.Errorf("got %v (%v), want %v", got, err, c.want)
			}
		})
	}
}
