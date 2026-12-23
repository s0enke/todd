export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/runport/cached/maps_test.go'
s=open(p).read()
def rep(a,b,n=None):
    global s
    assert s.count(a)==(n or s.count(a)) and s.count(a)>0, (a, s.count(a))
    s=s.replace(a,b)
rep("""// kept is a caching adapter over an in-memory one, with an empty map
// store: its tree scans as now, and lines are the lines it logged.
type kept struct {
	Maps
	inner *fake.Maps
	root  string
	lines [][]any
}""","""// kept is a caching adapter over an in-memory one, with an empty map
// store in memory: its tree scans as now, and lines are the lines it
// logged. Nothing here reads or writes a file.
type kept struct {
	Maps
	inner *fake.Maps
	store *covcache.Memory
	root  string
	lines [][]any
}""",1)
rep("""	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	k := &kept{inner: &fake.Maps{A: a}, root: t.TempDir()}
	k.Maps = Maps{
		Inner: k.inner,
""","""	k := &kept{inner: &fake.Maps{A: a}, store: &covcache.Memory{}, root: "/root"}
	k.Maps = Maps{
		Inner: k.inner,
		Kept:  k.store,
""",1)
rep("covcache.Save(k.root, ","k.store.Save(k.root, ",3)
rep("covcache.Load(k.root)","k.store.Latest(k.root)",6)
open(p,'w').write(s)
PY
cat > internal/runport/cached/maps_files_test.go <<'GO'
package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runport/fake"
)

// Integration, with the map store in files: a second adapter on the same
// root finds the first one's map and asks its inner adapter nothing.
func TestMapsKeepsItsMapsInFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	q := runport.MapQ{Tree: runport.Tree{Root: t.TempDir()}}
	over := func(inner *fake.Maps) Maps {
		return Maps{
			Inner: inner,
			Kept:  covcache.Files{},
			Scan:  func(runport.Tree) (Scanned, string) { return Scanned{Now: calc}, "" },
			Log:   func(string, ...any) {},
		}
	}
	first := &fake.Maps{A: runport.MapA{Map: both, Ran: both.Units}}
	if a := over(first).Map(q); a.Problem != "" || len(first.Asked) != 1 {
		t.Fatalf("problem = %q, asked = %v", a.Problem, first.Asked)
	}
	second := &fake.Maps{}
	if a := over(second).Map(q); len(a.Map.Units) != 2 || len(second.Asked) != 0 {
		t.Errorf("answer = %+v, asked = %v, want the kept map and no question", a, second.Asked)
	}
}
GO
cat > internal/covcache/store_test.go <<'GO'
package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The contract of a map store: the one in files and the one in memory
// answer alike, so a unit test on Memory says what Files does.
func TestMapStoresAnswerAlike(t *testing.T) {
	type store interface {
		Nearest(root string, now Tree) (Cache, bool)
		Save(root string, c Cache) error
	}
	of := func(test string, files map[string]string) Cache {
		return Cache{Tree: Tree{Files: files}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: test}}}}
	}
	for name, s := range map[string]store{"files": Files{}, "memory": &Memory{}} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := t.TempDir()
			nearest := func(root string, files map[string]string) string {
				c, ok := s.Nearest(root, Tree{Files: files})
				if !ok {
					return ""
				}
				return c.Map.Units[0].Test
			}
			if got := nearest(root, nil); got != "" {
				t.Fatalf("before a save: %q, want none", got)
			}
			ones, twos := map[string]string{"a.go": "1", "b.go": "1"}, map[string]string{"a.go": "2", "b.go": "2"}
			for _, c := range []Cache{of("TestOnes", ones), of("TestTwos", twos)} {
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
GO
