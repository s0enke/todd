export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat >> internal/base/kept.go <<'GO'

// With is the broker of b's maps for vcs: an expand step, until the broker
// holds its VCS itself.
func (b MapsBuilder) With(v vcs.VCS) boundMaps { return boundMaps{b, v} }

type boundMaps struct {
	b MapsBuilder
	v vcs.VCS
}

// For is the coverage maps port a run of l with c asks.
func (m boundMaps) For(l lang.Language, c runner.Config) testrun.Maps { return m.b(m.v, l, c) }
GO
