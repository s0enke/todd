export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/base/kept.go'
s=open(p).read()
a="var MapsFor MapsBuilder = runwire.Broker{}"
assert a in s; s=s.replace(a,"var MapsFor MapsBuilder = runwire.Broker{VCS: git.Adapter{}}")
s=s.replace('import (\n','import (\n\t"github.com/s0enke/todd/internal/git"\n',1)
open(p,'w').write(s)
PY
cat >> cmd/todd/configurator.go <<'GO'

// mapsBroker is the broker of the coverage maps port that main gives the
// core: the wiring's, over the VCS port's adapter.
func mapsBroker() base.MapsBuilder { return runwire.Broker{VCS: vcsPort()} }
GO
head -12 cmd/todd/configurator.go
