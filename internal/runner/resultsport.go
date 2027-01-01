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
	return cached.Results{Inner: plainResults{vcs, l, c}, Check: CacheOf(vcs, c)}
}

// Reports is the port for the reports of mutation runs as todd wires it
// (#1596): the caching adapter, with the check's store, over run.
func Reports(vcs vcs.VCS, c Config, run func(testrun.ReportQ) testrun.ReportA) testrun.Reports {
	return cached.Reports{Run: run, Check: CacheOf(vcs, c)}
}

// Outcomes is the port for the outcomes of whole runs of units as todd wires it
// (#1595): the caching adapter, with the check's store, over the real run.
func Outcomes(vcs vcs.VCS, l lang.Language, c Config) testrun.Outcomes {
	return cached.Outcomes{
		Run: func(q testrun.OutcomeQ) testrun.OutcomeA { return outcomeRun(vcs, l, c, q) },
		Command: func(units []lang.Unit) outcomes.Command {
			return func(limit func([]lang.Unit) time.Duration) []string { return UnitsCommand(l, c, limit, units) }
		},
		Argv:  func(units []lang.Unit) []string { return UnitsCommand(l, c, c.unitsLimit(), units) },
		Check: CacheOf(vcs, c),
	}
}

// Passes is the port for the package pass as todd wires it (#1595): the
// caching adapter, with the check's store. Nothing runs.
func Passes(vcs vcs.VCS, c Config) testrun.Passes {
	return cached.PackagePasses{Check: CacheOf(vcs, c)}
}

// Answers is the port for the answers that the detection map keeps, as todd
// wires it (#1596): the caching adapter, with the check's store.
func Answers(vcs vcs.VCS, c Config) testrun.KeptAnswers {
	return cached.NewAnswers(CacheOf(vcs, c))
}

// CacheOf is the cache of c's check; outside a check it keeps nothing.
func CacheOf(vcs vcs.VCS, c Config) cached.Check {
	if c.Outcomes == nil {
		return cached.Check{}
	}
	return cached.Check{
		Store:   func() *outcomes.Check { return c.Outcomes.Start(vcs, c) },
		Root:    c.Outcomes.Root,
		Confirm: c.Confirm,
		Log:     c.LogLine,
		Events:  c,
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

// Named runs the tests of q's names, in the copy that Units would run in, and
// logs what failed (#802).
func (p plainResults) Named(q testrun.NamedQ) (a testrun.NamedA) {
	dir := q.Dir
	if dir == "" {
		dir, a.Problem = ShadowWith(p.vcs, q.Root, q.Files, VendorOf(p.l)...)
		if a.Problem != "" {
			return a
		}
		defer func() { _ = os.RemoveAll(dir) }()
	}
	stdout, exit, timedOut, err := p.c.Run(dir, p.c.TestTimeout, p.l.NamedTestsCommand(p.c.TestTimeout, q.Names))
	LogFailures(p.l, p.c.Exec, stdout)
	a.Result, a.Cause = p.l.Parse(stdout)
	a.Units, a.TimedOut = p.l.UnitResults(stdout), timedOut
	if err != nil {
		a.Problem = "todd could not run the tests (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
	}
	a.Builds = !timedOut && err == nil && showsBuild(a.Result, a.Cause, exit)
	return a
}

// showsBuild says that a run by name that ended shows that every package of
// the tree builds (#1077): a test failed on its own, or the run exited 0.
// Output no one can read gives zero tests too, so the exit code decides there.
func showsBuild(r lang.Result, cause string, exit int) bool {
	return r == lang.Red && cause == "" || exit == 0 && (r == lang.Green || cause == "zero-tests")
}
