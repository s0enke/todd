export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/runport/keptmaps.go <<'GO'
package runport

import (
	"github.com/s0enke/todd/internal/covermap"
)

// KeptMaps is the port to the coverage maps kept between checks (#1597):
// the maps of a root's trees, and the map of its HEAD (#194), kept apart
// so checks of a dirty tree compare with HEAD.
type KeptMaps interface {
	// Latest is the map of root saved last.
	Latest(root string) (covermap.Cache, bool)
	// Nearest is the kept map of root whose tree differs least from now.
	Nearest(root string, now covermap.Tree) (covermap.Cache, bool)
	Save(root string, c covermap.Cache) error
	Head(root string) (covermap.Cache, bool)
	SaveHead(root string, c covermap.Cache) error
}

// CopyHead keeps root's map of HEAD as dir's too.
func CopyHead(k KeptMaps, root, dir string) {
	if head, ok := k.Head(root); ok {
		_ = k.SaveHead(dir, head)
	}
}

// HeadAsLatest keeps root's map of HEAD as the latest map of base.
func HeadAsLatest(k KeptMaps, root, base string) {
	if head, ok := k.Head(root); ok {
		_ = k.Save(base, head)
	}
}
GO
python3 - <<'PY'
p='internal/runport/cached/store.go'
s=open(p).read()
s=s.replace('''func (Files) Save(root string, c covermap.Cache) error { return Save(root, c) }
''','''func (Files) Save(root string, c covermap.Cache) error { return Save(root, c) }

func (Files) Latest(root string) (covermap.Cache, bool) { return Load(root) }

func (Files) Head(root string) (covermap.Cache, bool) { return LoadHead(root) }

func (Files) SaveHead(root string, c covermap.Cache) error { return SaveHead(root, c) }
''')
s=s.replace('''type Memory struct{ kept map[string][]covermap.Cache }
''','''type Memory struct {
	kept map[string][]covermap.Cache
	head map[string]covermap.Cache
}

func (m *Memory) Head(root string) (covermap.Cache, bool) {
	c, ok := m.head[root]
	return c, ok
}

func (m *Memory) SaveHead(root string, c covermap.Cache) error {
	if m.head == nil {
		m.head = map[string]covermap.Cache{}
	}
	m.head[root] = c
	return nil
}
''')
open(p,'w').write(s)
p='internal/runner/mapsport.go'
s=open(p).read()
s=s.replace('''type wiredMaps struct {''','''// Kept is the port to the kept maps as todd wires it (#1597): in files.
func Kept() runport.KeptMaps { return cached.Files{} }

type wiredMaps struct {''',1)
open(p,'w').write(s)
p='internal/runport/cached/store_test.go'
s=open(p).read()
s=s.replace('''	type store interface {
		Nearest(root string, now covermap.Tree) (covermap.Cache, bool)
		Save(root string, c covermap.Cache) error
	}
''','')
s=s.replace('map[string]store{"files": Files{}, "memory": &Memory{}}','map[string]runport.KeptMaps{"files": Files{}, "memory": &Memory{}}')
s=s.replace('''	"github.com/s0enke/todd/internal/lang"
''','''	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runport"
''',1)
s=s.replace('''			if got := nearest(t.TempDir(), ones); got != "" {
				t.Errorf("another root = %q, want none", got)
			}
''','''			if got := nearest(t.TempDir(), ones); got != "" {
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
			dir := t.TempDir()
			runport.CopyHead(s, root, dir)
			if c, ok := s.Head(dir); !ok || c.Map.Units[0].Test != "TestHead" {
				t.Errorf("copied head = %v, %v", c.Map.Units, ok)
			}
			runport.HeadAsLatest(s, root, dir)
			if c, ok := s.Latest(dir); !ok || c.Map.Units[0].Test != "TestHead" {
				t.Errorf("head as latest = %v, %v", c.Map.Units, ok)
			}
''')
open(p,'w').write(s)
PY
