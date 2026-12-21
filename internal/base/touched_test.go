package base

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

func TestTouched(t *testing.T) {
	hash := func(s string) string {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:])
	}
	ran := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Failed: true, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 2}}}}}
	for _, tc := range []struct {
		name  string
		base  string // calc.toy at the base
		mapAt string // calc.toy as the map ran it
		files map[string]string
		want  map[string]bool
	}{
		{"nothing changed", add, add, nil, map[string]bool{}},
		{"changed since the base", add + sub, add, nil, map[string]bool{"calc.toy": true}},
		{"set by the edit", add, add, map[string]string{"other.toy": mul}, map[string]bool{"other.toy": true}},
		{"not the version the map ran", add, add + sub, nil, map[string]bool{"calc.toy": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
			b, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": tc.base}, Step{})
			m := covcache.Cache{Tree: covcache.Tree{Files: map[string]string{"calc.toy": hash(tc.mapAt)}}, Map: ran}

			if got := Touched(toddignore.VCS, root, b, m, tc.files); !maps.Equal(got, tc.want) {
				t.Errorf("Touched = %v, want %v", got, tc.want)
			}
		})
	}
}
