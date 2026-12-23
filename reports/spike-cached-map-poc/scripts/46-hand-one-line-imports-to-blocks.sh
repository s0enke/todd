export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo && for f in internal/base/record.go; do sed -i 's|^import "github.com/s0enke/todd/internal/covcache"$|import (\n\t"github.com/s0enke/todd/internal/covcache"\n)|' $f; done
