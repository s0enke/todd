package check

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// okDeleter is an adapter whose deletion check says ok, deleting nothing.
type okDeleter struct {
	lang.Language
	ok bool
}

func (d okDeleter) Deleted(old, new []byte) (map[int]bool, bool) { return nil, d.ok }

// Whether an edit is a deletion is judged where the adapter can tell and
// the last green's map holds the file before it (#1002): then a deny may
// tell the agent to only delete. Otherwise it is not judged.
func TestRemovalJudged(t *testing.T) {
	old := []byte("old")
	sum := sha256.Sum256(old)
	held := covcache.Cache{Tree: covcache.Tree{Files: map[string]string{"calc.go": hex.EncodeToString(sum[:])}}}
	stale := covcache.Cache{Tree: covcache.Tree{Files: map[string]string{"calc.go": "another"}}}
	for name, tc := range map[string]struct {
		l    lang.Language
		m    covcache.Cache
		want bool
	}{
		"a deletion":                 {okDeleter{ok: true}, held, true},
		"more than a deletion":       {okDeleter{}, held, true},
		"a map of another version":   {okDeleter{ok: true}, stale, false},
		"an adapter without Deleter": {struct{ lang.Language }{}, held, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := removal(tc.l, tc.m, "calc.go", old, []byte("new"), judge.State{}); got.RemovalJudged != tc.want {
				t.Errorf("got %+v, want judged %v", got, tc.want)
			}
		})
	}
}
