package cached

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// provenOf is the proven map of a tree of one file with this content hash:
// one unit named after it.
func provenOf(h string) covermap.Taken {
	return covermap.Taken{Tree: covermap.Tree{Files: map[string]string{"calc.go": h}}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "Test" + h}}}}
}

// provenTests are the unit names of the proven maps on disk that the index
// lists, newest first; "" for one that cannot be read.
func provenTests(root string) []string {
	var tests []string
	idx, _ := cachedir.Read[[]entry](root, "proven-maps.json")
	for _, e := range idx {
		name := ""
		if c, ok := cachedir.Read[covermap.Taken](root, e.File); ok {
			name = c.Map.Units[0].Test
		}
		tests = append(tests, name)
	}
	return tests
}

// The three newest proven maps are kept, newest first, one for a tree
// (#1767), apart from the kept maps: neither store changes the other. A
// damaged index is written anew.
func TestSaveProven(t *testing.T) {
	for _, tc := range []struct {
		name  string
		trees []string
		index string // written before the last save, if not ""
		want  []string
	}{
		{"one", []string{"a"}, "", []string{"Testa"}},
		{"beyond three", []string{"a", "b", "c", "d"}, "", []string{"Testd", "Testc", "Testb"}},
		{"a tree saved again", []string{"a", "b", "a"}, "", []string{"Testa", "Testb"}},
		{"a damaged index", []string{"a", "b"}, "no index", []string{"Testb"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
			root := t.TempDir()
			if err := (Files{}).Save(root, provenOf("kept")); err != nil {
				t.Fatal(err)
			}
			for i, h := range tc.trees {
				if tc.index != "" && i == len(tc.trees)-1 {
					if err := cachedir.Write(root, "proven-maps.json", tc.index); err != nil {
						t.Fatal(err)
					}
				}
				if err := (Files{}).SaveProven(root, provenOf(h)); err != nil {
					t.Fatal(err)
				}
			}

			if got := provenTests(root); !slices.Equal(got, tc.want) {
				t.Errorf("proven maps %q, want %q", got, tc.want)
			}
			if kept, ok := (Files{}).Latest(root); !ok || kept.Map.Units[0].Test != "Testkept" {
				t.Errorf("the kept map: %v, %v; want it unchanged", kept.Map.Units, ok)
			}
		})
	}
}

// The oldest proven map's file goes with it, and a kept map of the same
// tree stays.
func TestSaveProvenRemovesTheOldest(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := t.TempDir()
	if err := (Files{}).Save(root, provenOf("a")); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).SaveProven(root, provenOf("a")); err != nil {
		t.Fatal(err)
	}
	idx, _ := cachedir.Read[[]entry](root, "proven-maps.json")
	if len(idx) != 1 {
		t.Fatalf("%d proven maps, want 1", len(idx))
	}
	oldest, _ := cachedir.Path(root, idx[0].File)

	for _, h := range []string{"b", "c", "d"} {
		if err := (Files{}).SaveProven(root, provenOf(h)); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := os.Stat(oldest); !os.IsNotExist(err) {
		t.Errorf("the oldest proven map's file: %v, want gone", err)
	}
	if _, ok := (Files{}).Latest(root); !ok {
		t.Error("the kept map of the same tree is gone")
	}
}
