package check

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// cannedDeleter is an adapter whose deletion check gives lines and ok.
type cannedDeleter struct {
	lang.Language
	lines map[int]bool
	ok    bool
}

func (d cannedDeleter) Deleted(old, new []byte) (map[int]bool, bool) { return d.lines, d.ok }

// An edit's removal facts (#1000): whether it only deletes, by the
// adapter's tokens, and the units of the last green's map that ran a line
// it deleted. An adapter without the check, an edit that does more, or a
// map of another version of the file gives none: today's verdict.
func TestRemovalFacts(t *testing.T) {
	old := []byte("old")
	sum := sha256.Sum256(old)
	m := covcache.Cache{
		Tree: covcache.Tree{Files: map[string]string{"calc.go": hex.EncodeToString(sum[:])}},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "p", Test: "TestA", Ran: []lang.Block{{File: "calc.go", From: 2, To: 3}}},
			{Package: "p", Test: "TestB", Ran: []lang.Block{{File: "calc.go", From: 5, To: 6}}},
		}},
	}
	other := covcache.Cache{Tree: covcache.Tree{Files: map[string]string{"calc.go": "another"}}, Map: m.Map}
	deletes := cannedDeleter{lines: map[int]bool{3: true}, ok: true}
	for name, tc := range map[string]struct {
		l    lang.Language
		m    covcache.Cache
		want judge.State
	}{
		"a deletion":                  {deletes, m, judge.State{Result: lang.Red, Deletion: true, RanDeleted: map[[2]string]bool{{"p", "TestA"}: true}}},
		"an adapter without it":       {struct{ lang.Language }{}, m, judge.State{Result: lang.Red}},
		"an edit that does more":      {cannedDeleter{ok: false}, m, judge.State{Result: lang.Red}},
		"a map of another version":    {deletes, other, judge.State{Result: lang.Red}},
	} {
		t.Run(name, func(t *testing.T) {
			got := removal(tc.l, tc.m, "calc.go", old, []byte("new"), judge.State{Result: lang.Red})

			if got.Result != tc.want.Result || got.Deletion != tc.want.Deletion || !maps.Equal(got.RanDeleted, tc.want.RanDeleted) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
