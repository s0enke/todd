package runner

import (
	"os"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs"
)

// Results is the test run port's results of tests as todd wires it (#1594):
// the caching adapter, with the check's store, over the plain run.
func Results(vcs vcs.VCS, l lang.Language, c Config) testrun.Results {
	return cached.Results{Inner: plainResults{vcs, l, c}, Check: cacheOf(vcs, c)}
}

// cacheOf is the cache of c's check; outside a check it keeps nothing.
func cacheOf(vcs vcs.VCS, c Config) cached.Check {
	if c.Outcomes == nil {
		return cached.Check{}
	}
	return cached.Check{
		Store:   func() *outcomes.Check { return c.Outcomes.Start(vcs, c) },
		Root:    c.Outcomes.Root,
		Confirm: c.Confirm,
		Log:     c.LogLine,
	}
}

// plainResults is the run of tests with nothing kept: it runs each unit it is
// asked for.
type plainResults struct {
	vcs vcs.VCS
	l   lang.Language
	c   Config
}

// Units runs in q's shadow copy or, without one, in its own, and then logs
// the package times too.
func (p plainResults) Units(q testrun.UnitsQ) (a testrun.UnitsA) {
	c, dir := p.c, q.Dir
	if dir == "" {
		dir, a.Problem = ShadowWith(p.vcs, q.Root, q.Files, VendorOf(p.l)...)
		if a.Problem != "" {
			return a
		}
		defer func() { _ = os.RemoveAll(dir) }()
		c.handed = map[string]time.Duration{}
	}
	var stdout []byte
	a.Result, a.Cause, stdout, a.Problem = Tests(p.l, c, dir, q.Units, q.First...)
	a.Results = p.l.UnitResults(stdout)
	if q.Dir == "" {
		logPackageTimes(p.l, c, q.Units, stdout)
	}
	return a
}
