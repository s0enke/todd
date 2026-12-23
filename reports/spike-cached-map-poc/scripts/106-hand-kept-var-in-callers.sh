export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
# rf inject writes the bare name Kept at callers in other packages: each gets its own variable first
for p in check mutation refactor result; do
cat > internal/$p/kept.go <<GO
package $p

import (
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
)

// Kept is the port to the kept maps this package asks.
var Kept runport.KeptMaps = runner.Kept()
GO
done
