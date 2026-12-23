export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/runport/fake/maps.go'
s=open(p).read()
s=s.replace('import "github.com/s0enke/todd/internal/runport"','import (\n\t"github.com/s0enke/todd/internal/runport"\n)')
open(p,'w').write(s)
PY
