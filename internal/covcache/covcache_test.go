package covcache

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// cached: calc.go holds Add (lines 3-5) and Sub (7-9); TestAdd ran Add,
// TestSub ran Sub.
func cached() Cache {
	return Cache{
		Tree: Tree{
			Files: map[string]string{"calc.go": "h1", "calc_test.go": "t1", "README": "r1"},
			Shapes: map[string]lang.Shape{"calc.go": {Skeleton: "s1", Funcs: map[string]lang.Func{
				"Add": {Body: "add1", From: 3, To: 5},
				"Sub": {Body: "sub1", From: 7, To: 9},
			}}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
		}},
	}
}

func TestStale(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*Tree)
		stale  []string
		all    bool
	}{
		{"nothing changed", func(*Tree) {}, nil, false},
		{"Sub's body", func(n *Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 10}
		}, []string{"TestSub"}, false},
		{"skeleton", func(n *Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: n.Shapes["calc.go"].Funcs}
		}, nil, true},
		{"test file", func(n *Tree) { n.Files["calc_test.go"] = "t2" }, nil, true},
		{"other file", func(n *Tree) { n.Files["README"] = "r2" }, nil, true},
		{"new file", func(n *Tree) { n.Files["data.txt"] = "d1" }, nil, true},
		{"file gone", func(n *Tree) { delete(n.Files, "README") }, nil, true},
		{"new func", func(n *Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Mul"] = lang.Func{Body: "mul1", From: 11, To: 13}
		}, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := cached()
			now := cached().Tree
			c.change(&now)
			stale, all := Stale(old, now)
			var got []string
			for _, u := range stale {
				got = append(got, u.Test)
			}
			if all != c.all || !slices.Equal(got, c.stale) {
				t.Errorf("got %v all=%v, want %v all=%v", got, all, c.stale, c.all)
			}
		})
	}
}

func TestScan(t *testing.T) {
	root := t.TempDir()
	for path, src := range map[string]string{
		"calc.go":         "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":    "package calc\n",
		"testdata/in.txt": "x",
		"sub/sub.go":      "package sub\n",
	} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Scan(root, golang.Go{})

	if err != nil {
		t.Fatal(err)
	}
	if files := slices.Sorted(maps.Keys(got.Files)); !slices.Equal(files, []string{"calc.go", "calc_test.go", "sub/sub.go", "testdata/in.txt"}) {
		t.Errorf("files %v", files)
	}
	if got.Files["calc.go"] == got.Files["calc_test.go"] || got.Files["calc.go"] == "" {
		t.Errorf("content hashes %v", got.Files)
	}
	if shapes := slices.Sorted(maps.Keys(got.Shapes)); !slices.Equal(shapes, []string{"calc.go", "sub/sub.go"}) {
		t.Errorf("shapes of %v, want the production files", shapes)
	}
	if _, ok := got.Shapes["calc.go"].Funcs["Add"]; !ok {
		t.Errorf("calc.go shape %+v has no Add", got.Shapes["calc.go"])
	}
}

// The cache lives in the user's cache dir, one per project root.
func TestSaveLoad(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	a, b := t.TempDir(), t.TempDir()
	if _, ok := Load(a); ok {
		t.Fatal("cache before any save")
	}
	if err := Save(a, cached()); err != nil {
		t.Fatal(err)
	}
	got, ok := Load(a)
	if !ok || !slices.EqualFunc(got.Map.Units, cached().Map.Units, func(x, y lang.Unit) bool { return x.Test == y.Test && slices.Equal(x.Ran, y.Ran) }) ||
		got.Tree.Shapes["calc.go"].Funcs["Sub"] != cached().Tree.Shapes["calc.go"].Funcs["Sub"] || got.Tree.Files["README"] != "r1" {
		t.Errorf("loaded %+v (ok %v), want what was saved", got, ok)
	}
	if _, ok := Load(b); ok {
		t.Error("another project's root sees the cache")
	}
}

// Merge replaces the re-run units and keeps the others.
func TestMerge(t *testing.T) {
	old := cached().Map
	rerun := lang.CoverageMap{Units: []lang.Unit{{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 9, To: 9}}}}}

	got := Merge(old, rerun)

	ran := map[string][]lang.Block{}
	for _, u := range got.Units {
		ran[u.Test] = u.Ran
	}
	want := map[string][]lang.Block{"TestAdd": {{File: "calc.go", From: 4, To: 4}}, "TestSub": {{File: "calc.go", From: 9, To: 9}}}
	if !maps.EqualFunc(ran, want, slices.Equal) {
		t.Errorf("got %v, want %v", ran, want)
	}
}
