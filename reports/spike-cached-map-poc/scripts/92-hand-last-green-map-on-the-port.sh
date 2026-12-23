export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/runport/keptmaps.go'
s=open(p).read()
s=s.replace('''	SaveHead(root string, c covermap.Cache) error
}''','''	SaveHead(root string, c covermap.Cache) error
	// LastGreen is the map of root's last green tree, kept apart too.
	LastGreen(root string) (covermap.Cache, bool)
	SaveLastGreen(root string, c covermap.Cache) error
}''')
open(p,'w').write(s)
p='internal/runport/cached/store.go'
s=open(p).read()
s=s.replace('''func (Files) SaveHead(root string, c covermap.Cache) error { return SaveHead(root, c) }
''','''func (Files) SaveHead(root string, c covermap.Cache) error { return SaveHead(root, c) }

func (Files) LastGreen(root string) (covermap.Cache, bool) {
	return cachedir.Read[covermap.Cache](root, "last-green-map.json")
}

func (Files) SaveLastGreen(root string, c covermap.Cache) error {
	return cachedir.Write(root, "last-green-map.json", c)
}
''')
s=s.replace('''	"github.com/s0enke/todd/internal/covermap"
''','''	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
''',1)
open(p,'w').write(s)
p='internal/runport/fake/store.go'
s=open(p).read()
s=s.replace('''	head map[string]covermap.Cache
}
''','''	head map[string]covermap.Cache
	last map[string]covermap.Cache
}

func (m *KeptMaps) LastGreen(root string) (covermap.Cache, bool) {
	c, ok := m.last[root]
	return c, ok
}

func (m *KeptMaps) SaveLastGreen(root string, c covermap.Cache) error {
	if m.last == nil {
		m.last = map[string]covermap.Cache{}
	}
	m.last[root] = c
	return nil
}
''',1)
open(p,'w').write(s)
p='internal/runport/cached/store_test.go'
s=open(p).read()
s=s.replace('''			dir := t.TempDir()
''','''			if _, ok := s.LastGreen(root); ok {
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
''',1)
s=s.replace("so a unit test on Memory says","so a unit test on the fake says")
open(p,'w').write(s)
PY
grep -n "last\b\|head\b" internal/runport/fake/store.go | head
