package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// The contract of a map store: the one in files and the one in memory
// answer alike, so a unit test on Memory says what Files does.
func TestMapStoresAnswerAlike(t *testing.T) {
	type store interface {
		Nearest(root string, now covermap.Tree) (covermap.Cache, bool)
		Save(root string, c covermap.Cache) error
	}
	of := func(test string, files map[string]string) covermap.Cache {
		return covermap.Cache{Tree: covermap.Tree{Files: files}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: test}}}}
	}
	for name, s := range map[string]store{"files": Files{}, "memory": &Memory{}} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := t.TempDir()
			nearest := func(root string, files map[string]string) string {
				c, ok := s.Nearest(root, covermap.Tree{Files: files})
				if !ok {
					return ""
				}
				return c.Map.Units[0].Test
			}
			if got := nearest(root, nil); got != "" {
				t.Fatalf("before a save: %q, want none", got)
			}
			ones, twos := map[string]string{"a.go": "1", "b.go": "1"}, map[string]string{"a.go": "2", "b.go": "2"}
			for _, c := range []covermap.Cache{of("TestOnes", ones), of("TestTwos", twos)} {
				if err := s.Save(root, c); err != nil {
					t.Fatal(err)
				}
			}
			if got := nearest(root, map[string]string{"a.go": "1", "b.go": "1", "c.go": "1"}); got != "TestOnes" {
				t.Errorf("nearest to the ones = %q", got)
			}
			if got := nearest(root, map[string]string{"a.go": "1", "b.go": "2"}); got != "TestTwos" {
				t.Errorf("as near to both = %q, want the one saved last", got)
			}
			if err := s.Save(root, of("TestOnesAgain", ones)); err != nil {
				t.Fatal(err)
			}
			if got := nearest(root, ones); got != "TestOnesAgain" {
				t.Errorf("a tree saved again = %q, want its new map", got)
			}
			if got := nearest(t.TempDir(), ones); got != "" {
				t.Errorf("another root = %q, want none", got)
			}
		})
	}
}
