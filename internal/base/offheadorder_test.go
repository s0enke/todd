package base

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// OffHead marks each kept content once, in the order of the files' names,
// so the record of one tree is the same in each run (roborev 2131 #6).
func TestAtHeadMarksEachContentOnceInNameOrder(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"keep": "k\n"})

	for range 10 { // map order is random: one run can give the names' order by chance
		r := greenAt(root, map[string]string{"a.txt": "2\n", "b.txt": "1\n", "c.txt": "2\n", "d.txt": "3\n"})

		if want := []string{hash("2\n"), hash("1\n"), hash("3\n")}; !slices.Equal(r.OffHead, want) {
			t.Fatalf("got %v; want %v", r.OffHead, want)
		}
	}
}
