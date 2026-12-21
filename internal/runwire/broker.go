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
func (b Broker) With(v vcs.VCS) interface {
	For(l lang.Language, c runner.Config) testrun.Maps
} {
	return Broker{v}
}

// For is the wired coverage maps port a run of l with c asks.
func (b Broker) For(l lang.Language, c runner.Config) testrun.Maps { return Maps(b.VCS, l, c) }
