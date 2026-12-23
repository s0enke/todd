export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/base/kept.go'
s=open(p).read()
a="""// MapsFor builds the port to the coverage maps a run with c asks.
var MapsFor = runner.Maps
"""
b="""// MapsBuilder builds the port to the coverage maps a run with c asks.
type MapsBuilder func(vcs vcs.VCS, l lang.Language, c runner.Config) runport.Maps

// MapsFor is the builder this package asks.
var MapsFor MapsBuilder = runner.Maps
"""
assert a in s; s=s.replace(a,b)
s=s.replace('import (\n','import (\n\t"github.com/s0enke/todd/internal/lang"\n\t"github.com/s0enke/todd/internal/vcs"\n',1)
open(p,'w').write(s)
PY
gofmt -l internal/base/kept.go 2>/dev/null; true
