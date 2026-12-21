package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The contract of a map store: the one in files and the one in memory
// answer alike, so a unit test on the fake says what Files does.
func TestMapStoresAnswerAlike(t *testing.T) {
	of := func(test string, files map[string]string) covermap.Cache {
		return covermap.Cache{Tree: covermap.Tree{Files: files}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: test}}}}
	}
	for name, s := range map[string]testrun.KeptMaps{"files": Files{}, "memory": &testruntest.KeptMaps{}} {
		t.Run(name, func(t *testing.T) {
			newFunction(t, s, of)
		})
	}
}

func newFunction(t *testing.T, s testrun.KeptMaps, of func(test string, files map[string]string) covermap.Cache) {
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
	if c, ok := s.Latest(root); !ok || c.Map.Units[0].Test != "TestOnesAgain" {
		t.Errorf("latest = %v, %v, want the map saved last", c.Map.Units, ok)
	}
	if _, ok := s.Head(root); ok {
		t.Error("a head map before one was saved")
	}
	if err := s.SaveHead(root, of("TestHead", twos)); err != nil {
		t.Fatal(err)
	}
	if c, ok := s.Head(root); !ok || c.Map.Units[0].Test != "TestHead" {
		t.Errorf("head = %v, %v, want the one saved", c.Map.Units, ok)
	}
	if c, _ := s.Latest(root); c.Map.Units[0].Test != "TestOnesAgain" {
		t.Errorf("latest after a head save = %v, want it unchanged", c.Map.Units)
	}
	if _, ok := s.LastGreen(root); ok {
		t.Error("a last-green map before one was saved")
	}
	if err := s.SaveLastGreen(root, of("TestGreen", ones)); err != nil {
		t.Fatal(err)
	}
	if c, ok := s.LastGreen(root); !ok || c.Map.Units[0].Test != "TestGreen" {
		t.Errorf("last green = %v, %v, want the one saved", c.Map.Units, ok)
	}
	if c, _ := s.Head(root); c.Map.Units[0].Test != "TestHead" {
		t.Errorf("head after a last-green save = %v, want it unchanged", c.Map.Units)
	}
	dir := t.TempDir()
	testrun.CopyHead(s, root, dir)
	if c, ok := s.Head(dir); !ok || c.Map.Units[0].Test != "TestHead" {
		t.Errorf("copied head = %v, %v", c.Map.Units, ok)
	}
	testrun.HeadAsLatest(s, root, dir)
	if c, ok := s.Latest(dir); !ok || c.Map.Units[0].Test != "TestHead" {
		t.Errorf("head as latest = %v, %v", c.Map.Units, ok)
	}
}
