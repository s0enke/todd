export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/base/kept.go'
s=open(p).read()
i=s.index('// MapsBuilder builds')
s=s[:i]+'''// MapsBuilder is the broker of the coverage maps port (Cockburn's repository
// broker, dependency lookup): the configuration root sets it, the core asks
// it which maps a run asks.
type MapsBuilder interface {
	// With is the broker for vcs: an expand step, until the broker holds
	// its VCS itself.
	With(v vcs.VCS) MapsBuilder
	// For is the coverage maps port a run of l with c asks.
	For(l lang.Language, c runner.Config) testrun.Maps
}

// MapsFor is the broker this package asks.
var MapsFor MapsBuilder = runwire.Broker{}
'''
open(p,'w').write(s)
PY
cat > internal/runwire/broker.go <<'GO'
package runwire

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Broker is the wiring's broker of the coverage maps port: the caching
// adapter over the plain one, for the run's language and config.
type Broker struct{ VCS vcs.VCS }

// With is b for v.
func (b Broker) With(v vcs.VCS) Broker { return Broker{v} }

// For is the wired coverage maps port a run of l with c asks.
func (b Broker) For(l lang.Language, c runner.Config) testrun.Maps { return Maps(b.VCS, l, c) }
GO
