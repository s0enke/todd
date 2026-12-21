package base

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// A changed file the record holds no content of is set back from HEAD when
// HEAD's hash is the record's; else it stays as on disk, and TreeKept
// names it (#1589).
func TestTreeKeptSetsBackFromHead(t *testing.T) {
	for _, tc := range []struct {
		name, head, want string
		kept             []string
	}{
		{"HEAD has the last green's", "1\n", "1\n", nil},
		{"HEAD has another", "0\n", "2\n", []string{"a.txt"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"a.txt": tc.head})
			r, _ := Next(toy.Toy{}, Record{}, map[string]string{"a.txt": "1\n"}, Step{Allowed: true, Green: true, Judged: true})
			fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")

			dir, kept, problem := TreeKept(toddignore.VCS, root, r)

			t.Cleanup(func() { _ = os.RemoveAll(dir) })
			a, err := os.ReadFile(filepath.Join(dir, "a.txt"))
			if problem != "" || err != nil || string(a) != tc.want || !slices.Equal(kept, tc.kept) {
				t.Errorf("got a.txt %q (%v), kept %v, problem %q; want %q, kept %v", a, err, kept, problem, tc.want, tc.kept)
			}
		})
	}
}
