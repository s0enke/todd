package start

import (
	"maps"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// After a check the seen tree is the tree that the check read at its start,
// with the edit if it was allowed. If a file changed since, or the deadline is
// past, the seen tree stays (Q157).
func TestAfterEdit(t *testing.T) {
	seen, edited := calc("older").code(), calc(sub).code()
	for _, tc := range []struct {
		name    string
		allowed bool
		changed bool
		until   time.Duration // from now; 0: no deadline
		want    files
	}{
		{"allowed", true, false, 0, edited},
		{"denied", false, false, 0, calc(add).code()},
		{"allowed, before the deadline", true, false, time.Hour, edited},
		{"allowed, a file changed", true, true, 0, seen},
		{"denied, a file changed", false, true, 0, seen},
		{"denied at the deadline", false, false, -time.Second, seen},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, calc(add))
			save(t, root, "seen-tree.json", seen.hashes())
			c.Read = calc(add)
			if tc.until != 0 {
				c.Until = time.Now().Add(tc.until)
			}
			if tc.changed {
				fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), "changed")
			}

			After(repo, toy.Toy{}, c, root, "./calc.toy", sub, tc.allowed) // the seen tree has the clean path

			if got := keptOf(root).seen; !maps.Equal(got, tc.want.hashes()) {
				t.Errorf("seen tree %v, want %v", got, tc.want.hashes())
			}
			if !maps.Equal(c.Read, calc(add)) {
				t.Errorf("the tree that the check read is now %v", c.Read)
			}
		})
	}
}
