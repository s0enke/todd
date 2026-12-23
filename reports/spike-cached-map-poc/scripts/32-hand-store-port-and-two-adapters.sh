export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/covcache/store.go <<'GO'
package covcache

import (
	"cmp"
	"maps"
	"slices"
)

// Files is the map store in files: the kept maps of a root in its cache
// directory.
type Files struct{}

func (Files) Nearest(root string, now Tree) (Cache, bool) { return Nearest(root, now) }

func (Files) Save(root string, c Cache) error { return Save(root, c) }

// Memory is the map store in memory, for unit tests: the maps of each
// root, the one saved last first. It keeps every map.
type Memory struct{ kept map[string][]Cache }

func (m *Memory) Nearest(root string, now Tree) (Cache, bool) {
	if len(m.kept[root]) == 0 {
		return Cache{}, false
	}
	return slices.MinFunc(m.kept[root], func(a, b Cache) int {
		return cmp.Compare(differing(a.Tree.Files, now.Files), differing(b.Tree.Files, now.Files))
	}), true
}

func (m *Memory) Save(root string, c Cache) error {
	if m.kept == nil {
		m.kept = map[string][]Cache{}
	}
	m.kept[root] = append([]Cache{c}, slices.DeleteFunc(m.kept[root], func(k Cache) bool {
		return maps.Equal(k.Tree.Files, c.Tree.Files) // one map per tree
	})...)
	return nil
}

// Latest is the map of root saved last.
func (m *Memory) Latest(root string) (Cache, bool) {
	if len(m.kept[root]) == 0 {
		return Cache{}, false
	}
	return m.kept[root][0], true
}
GO
python3 - <<'PY'
p='internal/runport/cached/maps.go'
s=open(p).read()
s=s.replace("""type Maps struct {
	Inner runport.Maps
""","""type Maps struct {
	Inner runport.Maps
	Kept  Store
""")
s=s.replace("""// Maps is Inner with""","""// Store is where the adapter keeps its maps, by root: in files, or in
// memory in a unit test.
type Store interface {
	Nearest(root string, now covcache.Tree) (covcache.Cache, bool)
	Save(root string, c covcache.Cache) error
}

// Maps is Inner with""")
assert s.count("covcache.Nearest(q.Root, now)")==1 and s.count("covcache.Save(q.Root, ")==2
s=s.replace("covcache.Nearest(q.Root, now)","c.Kept.Nearest(q.Root, now)").replace("covcache.Save(q.Root, ","c.Kept.Save(q.Root, ")
open(p,'w').write(s)
p='internal/runner/mapsport.go'
s=open(p).read()
assert s.count("		Inner: passesStored{plainMaps{w.l, w.c, cp}, w.vcs, w.c},\n")==1
s=s.replace("		Inner: passesStored{plainMaps{w.l, w.c, cp}, w.vcs, w.c},\n","		Inner: passesStored{plainMaps{w.l, w.c, cp}, w.vcs, w.c},\n		Kept:  covcache.Files{},\n")
open(p,'w').write(s)
PY
