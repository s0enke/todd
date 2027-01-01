package runner

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

type Config struct {
	Exec
	TestTimeout     time.Duration
	MutationTimeout time.Duration // the whole mutation run
	Deadline        time.Duration // the whole check (#82)
	Cache           string        // the outcome store's directory (#348); "" = in the user cache dir
	// PassOne runs each package's pass one through the embedded helper
	// (#1090), by default since #1093; TODD_PASS_ONE=wrapper selects the
	// mutation tool's own run.
	PassOne bool
	// MutantsOff switches the mutant runs of a check off (TODD_MUTANTS=off,
	// #2260); they are on by default.
	MutantsOff bool
	// Bad names each TODD_* time setting that is no duration, and a
	// TODD_MUTANTS that is not on or off; a check denies at its start (#523).
	Bad error
	// Project is the VCS port's name of the project the root is a copy of
	// (#2079); "" when it has none: the root's path counts then.
	Project string
	// Outcomes is the check's outcome cache; nil outside one.
	Outcomes *OutcomeCache
	// Checkpoint keeps a checkpoint's toolchain fingerprint for
	// MapEnvironment (#1833); it stores no outcomes. Nil outside one.
	Checkpoint *OutcomeCache
	// Listings are the check's dependency listings (List, #1834); nil
	// outside one.
	Listings *Listings
	// Flight are the check's coverage map questions being answered now
	// (#2067); nil outside an edit's check.
	Flight *Flight
	// LastGreenMap is the check's one run that maps the last green
	// (base.LastGreenMapped, #1422); nil outside an edit's check.
	LastGreenMap *Attempt
	// Base is the git tree-ish the check finds its changes against (#557):
	// HEAD for the hook and, until #280, for checkpoints.
	Base string
	// T0: without a record, the check finds its changes against T0, the
	// tree of todd's first check (Q86, #560), not Base. An edit's check;
	// checkpoints keep Base (#562).
	T0 bool
	// Read are the listed files of the root with their content, as an
	// edit's check read them at its start (Q157): the check saves nothing
	// of a tree with other files. Nil outside an edit's check.
	Read map[string]string
	// UnitTimeout is the test runner's own timeout for a run of units; 0
	// = TestTimeout (#396).
	UnitTimeout time.Duration
	// FirstFailure: a run of units stops at the first failing test if the
	// language can (lang.FailFast, Q80), for runs that only ask whether any
	// test fails. Off: every test runs, as before and after an edit.
	FirstFailure bool
	// Confirm: a confirmation run of a lost mutant (Q89, #549). It takes no
	// stored run and runs alone; its result replaces the stored one.
	Confirm bool
	// Slots are pass one's package slots (#1427): each package of a
	// parallel pass one holds one, and a rerun alone holds them all; nil
	// outside one. Never Acquire while holding: release first.
	Slots *semaphore.Weighted
	// handed, if not nil, keeps the limit each package's go test call got
	// in a units run (#522), for its package time line.
	handed map[string]time.Duration
}

// unitsLimit is the limit of each go test call of a run of units under c:
// its runner timeout, the same for every call (Q84). It notes each call's
// packages in c.handed.
func (c Config) unitsLimit() func([]lang.Unit) time.Duration {
	d := cmp.Or(c.UnitTimeout, c.TestTimeout)
	return func(call []lang.Unit) time.Duration {
		for _, u := range call {
			if c.handed != nil {
				c.handed[u.Package] = d
			}
		}
		return d
	}
}

// UnitsCommand is l's command for a run of units under c: the one that
// stops at the first failing test if c asks for it and l has one (Q80).
// limit gives each go test call its limit (Q84). first are the first-pass
// units: whole-package units that run after units, one at a time in order,
// until one passes, if l can (lang.FirstPass, #418); else, or with
// FirstFailure, they run with units.
func UnitsCommand(l lang.Language, c Config, limit func([]lang.Unit) time.Duration, units []lang.Unit, first ...lang.Unit) []string {
	if f, ok := l.(lang.FirstPass); ok && first != nil && !c.FirstFailure {
		return f.FirstPassCommand(limit, units, first)
	}
	units = append(units[:len(units):len(units)], first...) // a copy: the caller's units stay
	if f, ok := l.(lang.FailFast); ok && c.FirstFailure {
		return f.FirstFailureCommand(limit, units)
	}
	return l.UnitsCommand(limit, units)
}

// LogTo returns c that also appends its metrics lines to file.
func (c Config) LogTo(file string) Config {
	c.Log = file
	return c
}

// LoadConfig reads the config from the process env (later also from
// todd.yaml).
func LoadConfig() Config {
	return ConfigFrom([]string{
		"TODD_TEST_TIMEOUT=" + os.Getenv("TODD_TEST_TIMEOUT"),
		"TODD_MUTATION_TIMEOUT=" + os.Getenv("TODD_MUTATION_TIMEOUT"),
		"TODD_EXEC=" + os.Getenv("TODD_EXEC"),
		"TODD_DEADLINE=" + os.Getenv("TODD_DEADLINE"),
		"TODD_METRICS=" + os.Getenv("TODD_METRICS"),
		"TODD_CACHE=" + os.Getenv("TODD_CACHE"),
		"TODD_PASS_ONE=" + os.Getenv("TODD_PASS_ONE"),
		"TODD_MUTANTS=" + os.Getenv("TODD_MUTANTS"),
	})
}

// ConfigFrom builds the config from KEY=VALUE pairs as an env holds them
// (#174): TODD_* set the config (empty = default), every other pair goes
// to each command todd runs.
func ConfigFrom(kvs []string) Config {
	c := Config{TestTimeout: 5 * time.Minute, MutationTimeout: 4 * time.Minute, Deadline: 9 * time.Minute, PassOne: true}
	for _, kv := range kvs {
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "TODD_TEST_TIMEOUT":
			c.TestTimeout = c.duration(k, v, c.TestTimeout)
		case "TODD_MUTATION_TIMEOUT":
			c.MutationTimeout = c.duration(k, v, c.MutationTimeout)
		case "TODD_DEADLINE":
			c.Deadline = c.duration(k, v, c.Deadline)
		case "TODD_EXEC":
			c.ExecPrefix = v
		case "TODD_METRICS":
			c.Metrics = v
		case "TODD_CACHE":
			c.Cache = v
		case "TODD_PASS_ONE":
			c.PassOne = v != "wrapper"
		case "TODD_MUTANTS":
			c.MutantsOff = v == "off"
			if v != "" && v != "on" && v != "off" {
				c.Bad = errors.Join(c.Bad, fmt.Errorf("%s: %q is not on or off", k, v))
			}
		default:
			c.Env = append(c.Env, kv)
		}
	}
	return c
}

// duration is time setting k's value v, or def if v is empty. A v that is
// no duration keeps def and is noted in c.Bad.
func (c *Config) duration(k, v string, def time.Duration) time.Duration {
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		c.Bad = errors.Join(c.Bad, fmt.Errorf("%s: %w", k, err))
		return def
	}
	return d
}

// OutcomeCache is a check's outcome cache (#348) for language l in root,
// started at its first lookup: the toolchain fingerprint runs once per
// check.
type OutcomeCache struct {
	Lang        lang.Language
	Root        string
	once        sync.Once
	mu          sync.Mutex // c for Lookups, which may come while a check past its deadline still runs (#1775)
	c           *outcomes.Check
	printed     sync.Once
	fingerprint []byte // the toolchain fingerprint's stdout
	ran         bool   // it ran (outcomes.Fingerprinted)
}

// Start starts the cache; nil outside a check.
func (oc *OutcomeCache) Start(vcs vcs.VCS, c Config) *outcomes.Check {
	if oc == nil {
		return nil
	}
	oc.once.Do(func() {
		oc.fingerprinted(c)
		started := outcomes.StartWith(vcs, c.Cache, oc.run(c), oc.fingerprint, oc.ran)
		oc.mu.Lock()
		oc.c = started
		oc.mu.Unlock()
	})
	return oc.c
}

// Lookups is the count of the check's store lookups and their total time
// (#1591): none before the cache starts.
func (oc *OutcomeCache) Lookups() (int, time.Duration) {
	oc.mu.Lock()
	defer oc.mu.Unlock()
	return oc.c.Lookups()
}

// Toolchain fingerprints the check's toolchain for the coverage map
// (#967): its stdout, compared whole, never read; empty without a
// fingerprint, or when it fails.
func (oc *OutcomeCache) Toolchain(c Config) string {
	oc.fingerprinted(c)
	if !oc.ran {
		return ""
	}
	return string(oc.fingerprint)
}

// MapEnvironment is what a coverage map of root is built in: the outcome
// key's toolchain fingerprint (#967), exec prefix and env (#1786). The
// fingerprint is the check's, else the checkpoint's, else its own, so all
// agree on the maps they share.
func MapEnvironment(l lang.Language, c Config, root string) string {
	oc := cmp.Or(c.Outcomes, c.Checkpoint, &OutcomeCache{Lang: l, Root: root})
	r := oc.run(c)
	r.Fingerprint = oc.Toolchain(c)
	return r.Environment()
}

// run is the part of the check's runs that c gives, for the outcome key
// and the coverage map alike.
func (oc *OutcomeCache) run(c Config) outcomes.Run {
	return outcomes.Run{Root: oc.Root, Project: c.Project, Clone: cloneAt(oc.Root), ExecPrefix: c.ExecPrefix, Env: c.Env}
}

// fingerprinted runs the toolchain fingerprint once per check (#967).
func (oc *OutcomeCache) fingerprinted(c Config) {
	oc.printed.Do(func() {
		oc.fingerprint, oc.ran = outcomes.Fingerprinted(oc.Lang, func(argv []string) ([]byte, int, bool, error) {
			return c.Run(oc.Root, c.TestTimeout, argv)
		})
	})
}

// Alone keeps other mutant runs out while a timed-out one runs again (#397).
var Alone sync.RWMutex

// RerunTimeout is run's result. A run that timed out may only have been
// slow under load, so it runs once more, alone, and that result stands
// (#397); a mutant that hangs times out again.
func RerunTimeout(run func() (lang.Result, string, map[lang.UnitID]bool, string)) (lang.Result, string, map[lang.UnitID]bool, string) {
	Alone.RLock()
	r, cause, results, problem := run()
	Alone.RUnlock()
	if cause != "timeout" {
		return r, cause, results, problem
	}
	Alone.Lock()
	defer Alone.Unlock()
	return run()
}

// Rerun is run's result through RerunTimeout or, for a confirmation run
// (Q89), one run alone: it waits for the runs in flight, and none starts
// beside it.
func (c Config) Rerun(run func() (lang.Result, string, map[lang.UnitID]bool, string)) (lang.Result, string, map[lang.UnitID]bool, string) {
	if !c.Confirm {
		return RerunTimeout(run)
	}
	Alone.Lock()
	defer Alone.Unlock()
	return run()
}

// RunAlone is Rerun for a run of all tests (#865): one already uses every
// core, so it holds the lock by itself from the start. A timeout runs once
// more, still alone (Q77); a confirmation run (Q89) runs once.
func (c Config) RunAlone(run func() (lang.Result, string, map[lang.UnitID]bool, string)) (lang.Result, string, map[lang.UnitID]bool, string) {
	Alone.Lock()
	defer Alone.Unlock()
	r, cause, results, problem := run()
	if cause != "timeout" || c.Confirm {
		return r, cause, results, problem
	}
	return run()
}

// StoredUnits is the stored run of units with files set, if a check stored
// one (#349); a hit is logged as a stored run. A confirmation run takes
// none (Q89).
func StoredUnits(vcs vcs.VCS, l lang.Language, c Config, set map[string]string, units []lang.Unit) (outcomes.Outcome, bool) {
	if c.Confirm {
		return outcomes.Outcome{}, false
	}
	o, whose, ok := c.Outcomes.Start(vcs, c).GetFrom(set, UnitsOutcomeCommand(l, c, units))
	if ok {
		c.Emit(domainevent.StoredRunTaken{Argv: UnitsCommand(l, c, c.unitsLimit(), units), Clone: whose})
	}
	return o, ok
}

// UnitsOutcomeCommand is a units run's command in the outcome store.
func UnitsOutcomeCommand(l lang.Language, c Config, units []lang.Unit) outcomes.Command {
	return func(limit func([]lang.Unit) time.Duration) []string { return UnitsCommand(l, c, limit, units) }
}

// UnitsOutcome is a pass-2 run through the check's outcome cache (#349): a
// run stored before does not run again, a new one is stored the moment it
// ends (Q74). The outcome says why a result is amber (#707).
func UnitsOutcome(vcs vcs.VCS, l lang.Language, c Config, root string, set map[string]string, units []lang.Unit) (outcomes.Outcome, string) {
	if o, ok := StoredUnits(vcs, l, c, set, units); ok {
		return o, ""
	}
	a := outcomeRun(vcs, l, c, testrun.OutcomeQ{Root: root, Files: set, Units: units})
	o := outcomes.Outcome{Result: a.Result, Cause: a.Cause, Units: a.Units}
	c.Outcomes.Start(vcs, c).Put(set, UnitsOutcomeCommand(l, c, units), o)
	return o, a.Problem
}

// outcomeRun runs the units of q, once more after a timeout (Q77). A run of
// all tests is alone from its start (#865).
func outcomeRun(vcs vcs.VCS, l lang.Language, c Config, q testrun.OutcomeQ) (a testrun.OutcomeA) {
	rerun := c.Rerun
	if q.Units == nil {
		rerun = c.RunAlone
	}
	a.Result, a.Cause, a.Units, a.Problem = rerun(func() (lang.Result, string, map[lang.UnitID]bool, string) {
		return UnitsRunBy(vcs, l, c, q.Root, q.Files, q.Units)
	})
	return a
}

// UnitsResult is result.Of for only these test units, or all if nil,
// and whether each unit passed (#230).
func UnitsResult(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, units []lang.Unit) (r lang.Result, results map[lang.UnitID]bool, problem string) {
	r, _, results, problem = UnitsRunBy(vcs, l, c, root, files, units)
	return r, results, problem
}

// UnitsRunBy is UnitsResult with why a result is amber; vcs is the port
// that lists the ignored files.
func UnitsRunBy(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, units []lang.Unit) (r lang.Result, cause string, results map[lang.UnitID]bool, problem string) {
	a := UnitsRun(vcs, l, c, testrun.UnitsQ{Root: root, Files: files, Units: units})
	return a.Result, a.Cause, a.Results, a.Problem
}

// UnitsRun is the port's answer to q (Results), but a problem if the check is
// past its deadline; vcs is the port that lists the ignored files.
func UnitsRun(vcs vcs.VCS, l lang.Language, c Config, q testrun.UnitsQ) testrun.UnitsA {
	if !c.Until.IsZero() && !time.Now().Before(c.Until) { // killed at once, a run would only count as timed out (#330)
		return testrun.UnitsA{Problem: "the check is past TODD_DEADLINE (" + c.Deadline.String() + ")"}
	}
	return Results(vcs, l, c).Units(q)
}

// UnitsIn is the port's answer (Results) for units (all if nil) of root with
// files set, in shadow, a shadow copy of that tree. Its stdout is always nil
// (#1594): no caller reads it.
func UnitsIn(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, shadow string, units []lang.Unit) (r lang.Result, cause string, results map[lang.UnitID]bool, stdout []byte, problem string) {
	a := Results(vcs, l, c).Units(testrun.UnitsQ{Root: root, Files: files, Units: units, Dir: shadow})
	return a.Result, a.Cause, a.Results, nil, a.Problem
}

// logPackageTimes appends one metrics line per package of a units run: its
// time and result, its units' time in the coverage map (none if the map has
// not timed one) and the run's limit (#515, Q83).
func logPackageTimes(l lang.Language, c Config, units []lang.Unit, stdout []byte) {
	t, ok := l.(lang.PackageTimer)
	if !ok {
		return
	}
	sum, untimed := map[string]time.Duration{}, map[string]bool{}
	for _, u := range units {
		sum[u.Package] += u.Elapsed
		untimed[u.Package] = untimed[u.Package] || u.Elapsed == 0
	}
	for pkg, p := range t.PackageTimes(stdout) {
		var expected any
		// A package with no unit in units has no time either (roborev 545).
		if _, ok := sum[pkg]; ok && !untimed[pkg] {
			expected = sum[pkg].Milliseconds()
		}
		result := "fail"
		if p.Passed {
			result = "pass"
		}
		c.Emit(domainevent.PackageTimed{Package: pkg, ExpectedMs: expected, Actual: p.Elapsed, Result: result, Limit: c.handed[pkg]})
	}
}

// ErrAtDeadline is the run error of a coverage run that the check's
// deadline stopped before its own limit (#2044).
var ErrAtDeadline = errors.New("the check's deadline stopped the run")

// CoverageUnits is the real run of a coverage map: it writes the files of
// the adapter's units command (l.Units) into shadow, runs it for only's
// units (every unit if nil) with coverage and parses the output. It reads
// no kept map and saves none.
func CoverageUnits(l lang.Language, c Config, only []lang.Unit, shadow string) (error, bool, error, lang.CoverageMap, error) {
	a := l.Units(c.TestTimeout, Once(only))
	return CoverageOf(shadow, a, c, l)
}

// CoverageOf is CoverageUnits of the units command a.
func CoverageOf(shadow string, a *lang.Analysis, c Config, l lang.Language) (error, bool, error, lang.CoverageMap, error) {
	if err := WriteFiles(shadow, a.Files); err != nil {
		return err, false, nil, lang.CoverageMap{}, nil
	}
	c.Stdin = a.Stdin
	ran, err := c.RunTests(shadow, c.TestTimeout, a.Argv)
	if ran.TimedOut && ran.AtDeadline {
		return nil, true, ErrAtDeadline, lang.CoverageMap{}, nil
	}
	if ran.TimedOut {
		return nil, true, fmt.Errorf("the run took longer than TODD_TEST_TIMEOUT (%s)", c.TestTimeout), lang.CoverageMap{}, nil
	}
	LogFailures(l, c.Exec, ran.Stdout)
	cov, perr := l.ParseUnits(ran.Stdout)
	if ran.Exit != 0 && !errors.Is(perr, lang.ErrNoBuild) { // e.g. an exec prefix that printed its error (#2065)
		err = ErrTestCommand{ran.Exit, cmp.Or(ran.Stderr, tail(string(ran.Stdout), 3))}
	}
	return nil, ran.TimedOut, err, cov, perr
}

// Once is units without repeats, in their order, and without a data set of
// a unit listed too (#816): that one runs it, by Forget's prefix rule. A
// package listed whole (test "") runs every unit of it. Nil (every unit)
// stays nil, and an empty list (none) stays empty.
func Once(units []lang.Unit) []lang.Unit {
	listed := map[lang.UnitID]bool{}
	for _, u := range units {
		listed[lang.UnitID{u.Package, u.Test}] = true
	}
	out := units[:0:0] // no capacity: an append never writes to the caller's array
	seen := map[lang.UnitID]bool{}
	for _, u := range units {
		k := lang.UnitID{u.Package, u.Test}
		under := u.Test != "" && listed[lang.UnitID{u.Package, ""}]
		for i := range len(u.Test) {
			under = under || u.Test[i] == '/' && listed[lang.UnitID{u.Package, u.Test[:i]}]
		}
		if seen[k] || under {
			continue
		}
		seen[k] = true
		out = append(out, u)
	}
	return out
}

// Tests is testResult and the test command's stdout.
func Tests(l lang.Language, c Config, dir string, units []lang.Unit, first ...lang.Unit) (r lang.Result, cause string, stdout []byte, problem string) {
	result, cause, stdout, err := RunTests(l, c, dir, units, first...)
	var failed ErrTestCommand
	if errors.As(err, &failed) {
		return 0, "", nil, failed.Error() + ": check TODD_EXEC and that Docker or the toolchain runs"
	}
	if err != nil {
		return 0, "", nil, "todd could not run the tests (" + err.Error() + "): check that the toolchain is installed and on PATH"
	}
	return result, cause, stdout, ""
}

// RunTests runs the language's test command (only units unless nil, with
// their first-pass units, see UnitsCommand), behind the exec prefix, from
// the project root and returns its result and stdout.
func RunTests(l lang.Language, c Config, root string, units []lang.Unit, first ...lang.Unit) (lang.Result, string, []byte, error) {
	argv := l.TestCommand(c.TestTimeout)
	if units != nil {
		argv = UnitsCommand(l, c, c.unitsLimit(), units, first...)
	}
	stdout, _, timedOut, err := c.Run(root, c.TestTimeout, argv)
	if timedOut {
		return lang.Amber, "timeout", nil, nil
	}
	if err != nil {
		return 0, "", nil, err
	}
	LogFailures(l, c.Exec, stdout)
	r, cause := l.Parse(stdout)
	return r, cause, stdout, nil
}

// Parallel calls f(0..n-1), at most limit at a time.
func Parallel(n, limit int, f func(i int)) {
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			f(i)
		}()
	}
	wg.Wait()
}

// VendorOf is the folder of l's dependencies that the exec prefix mounts, for
// shadowCopy; none if l is not lang.Vendored (#287).
func VendorOf(l lang.Language) []string {
	if v, ok := l.(lang.Vendored); ok {
		dir, _ := v.Vendor()
		return []string{dir}
	}
	return nil
}
