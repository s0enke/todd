export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/base/kept.go <<'GO'
package base

import (
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
)

// Kept is the port to the kept maps this package asks.
var Kept runport.KeptMaps = runner.Kept()
GO
