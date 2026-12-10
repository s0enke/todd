package check

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// fileDeleter is an adapter whose deletion check answers by the new
// content.
type fileDeleter struct {
	lang.Language
	lines map[string]map[int]bool // by new content; absent: no deletion
}

func (d fileDeleter) Deleted(old, new []byte) (map[int]bool, bool) {
	lines, ok := d.lines[string(new)]
	return lines, ok
}

// The tests a removal broke are derived, not stored (#1001): when every
// production file changed since the last green only deletes, the units of
// the last green's map that ran one of the deleted lines; else none.
func TestRanRemoved(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	m := covcache.Cache{
		Tree: covcache.Tree{Files: map[string]string{"a.go": hash("a old"), "b.go": hash("b old")}},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "p", Test: "TestA", Ran: []lang.Block{{File: "a.go", From: 2, To: 3}}},
			{Package: "p", Test: "TestB", Ran: []lang.Block{{File: "b.go", From: 5, To: 5}}},
			{Package: "p", Test: "TestC", Ran: []lang.Block{{File: "a.go", From: 9, To: 9}}},
		}},
	}
	was := map[string]string{"a.go": "a old", "b.go": "b old"}
	l := fileDeleter{lines: map[string]map[int]bool{"a new": {3: true}, "b new": {5: true}}}
	for name, tc := range map[string]struct {
		now  map[string]string
		want map[lang.UnitID]bool
		ok   bool
	}{
		"two files that only delete": {map[string]string{"a.go": "a new", "b.go": "b new"}, map[lang.UnitID]bool{{"p", "TestA"}: true, {"p", "TestB"}: true}, true},
		"a file that does more":      {map[string]string{"a.go": "a new", "b.go": "b more"}, nil, false},
		"no production change":       {map[string]string{}, nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := ranRemoved(l, m, was, tc.now)

			if ok != tc.ok || !maps.Equal(got, tc.want) {
				t.Errorf("got %v, %v; want %v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
