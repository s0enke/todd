package check

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// staleDeleter is an adapter whose deletion check says the edit only
// deletes.
type staleDeleter struct{ lang.Language }

func (staleDeleter) Deleted(old, new []byte) (map[int]bool, bool) { return nil, true }

// A removal the last green's map holds another version of the file for
// names the file (#1297), so the deny can say why the removal route was
// not taken; a held file takes the route as before.
func TestRemovalStale(t *testing.T) {
	old := []byte("old")
	sum := sha256.Sum256(old)
	held := covcache.Cache{Tree: covcache.Tree{Files: map[string]string{"calc.go": hex.EncodeToString(sum[:])}}}
	stale := covcache.Cache{Tree: covcache.Tree{Files: map[string]string{"calc.go": "another"}}}
	for name, tc := range map[string]struct {
		l        lang.Language
		m        covcache.Cache
		want     string
		deletion bool
	}{
		"a map of another version":   {staleDeleter{}, stale, "calc.go", false},
		"a held file":                {staleDeleter{}, held, "", true},
		"an adapter without Deleter": {struct{ lang.Language }{}, stale, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			got := removal(tc.l, tc.m, "calc.go", old, []byte("new"), judge.State{})

			if got.RemovalStale != tc.want || got.Deletion != tc.deletion {
				t.Errorf("got stale %q, deletion %v; want %q, %v", got.RemovalStale, got.Deletion, tc.want, tc.deletion)
			}
		})
	}
}
