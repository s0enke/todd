export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo && cat >> internal/runport/maps.go <<'GO'

// UnitsMap asks m for the map of root with files set, of every unit: the
// question most of the core asks.
func UnitsMap(m Maps, root string, files map[string]string) (lang.CoverageMap, string) {
	a := m.Map(MapQ{Tree: Tree{Root: root, Files: files}})
	return a.Map, a.Problem
}
GO
