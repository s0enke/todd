package runner

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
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
	// Bad names each TODD_* time setting that is no duration; a check
	// denies at its start (#523).
	Bad error
	// Outcomes is the check's outcome cache; nil outside one.
	Outcomes *OutcomeCache
	// Listings are the check's dependency listings (List, #1834); nil
	// outside one.
	Listings *Listings
	// Base is the git tree-ish the check finds its changes against (#557):
	// HEAD for the hook and, until #280, for checkpoints.
	Base string
	// T0: without a record, the check finds its changes against T0, the
	// tree of todd's first check (Q86, #560), not Base. An edit's check;
	// checkpoints keep Base (#562).
	T0 bool
	// UnitTimeout is the test runner's own timeout for a run of units; 0
	// = TestTimeout (#396).
	UnitTimeout time.Duration
	// FirstFailure: a run of units stops at the first failing test if the
	// language can (lang.FailFast, Q80), for runs that only ask whether any
	// test fails. Off: every test runs, as before and after an edit.
	FirstFailure bool
	// FirstPass: whole-package units a run of units runs after its units,
	// one at a time in order, until one passes, if the language can
	// (lang.FirstPass, #418); without it, or with FirstFailure, they run
	// with the units.
	FirstPass []lang.Unit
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
// limit gives each go test call its limit (Q84).
func UnitsCommand(l lang.Language, c Config, limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	if f, ok := l.(lang.FirstPass); ok && c.FirstPass != nil && !c.FirstFailure {
		return f.FirstPassCommand(limit, units, c.FirstPass)
	}
	units = append(units[:len(units):len(units)], c.FirstPass...) // a copy: the caller's units stay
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
// fingerprint is the check's, else (a checkpoint) its own, so both agree
// on the maps they share.
func MapEnvironment(l lang.Language, c Config, root string) string {
	oc := c.Outcomes
	if oc == nil {
		oc = &OutcomeCache{Lang: l, Root: root}
	}
	r := oc.run(c)
	r.Fingerprint = oc.Toolchain(c)
	return r.Environment()
}

// run is the part of the check's runs that c gives, for the outcome key
// and the coverage map alike.
func (oc *OutcomeCache) run(c Config) outcomes.Run {
	return outcomes.Run{Root: oc.Root, ExecPrefix: c.ExecPrefix, Env: c.Env}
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
	o, ok := c.Outcomes.Start(vcs, c).Get(set, UnitsOutcomeCommand(l, c, units))
	if ok {
		c.LogLine("stored run", "argv", UnitsCommand(l, c, c.unitsLimit(), units))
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
	rerun := c.Rerun
	if units == nil { // all tests (#865)
		rerun = c.RunAlone
	}
	r, cause, results, problem := rerun(func() (lang.Result, string, map[lang.UnitID]bool, string) {
		return UnitsRunBy(vcs, l, c, root, set, units)
	})
	o := outcomes.Outcome{Result: r, Cause: cause, Units: results}
	c.Outcomes.Start(vcs, c).Put(set, UnitsOutcomeCommand(l, c, units), o)
	return o, problem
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
	if !c.Until.IsZero() && !time.Now().Before(c.Until) { // killed at once, a run would only count as timed out (#330)
		return r, cause, results, "the check is past TODD_DEADLINE (" + c.Deadline.String() + ")"
	}
	shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
	if problem != "" {
		return r, cause, results, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	c.handed = map[string]time.Duration{}
	r, cause, results, stdout, problem := UnitsIn(vcs, l, c, root, files, shadow, units)
	logPackageTimes(l, c, units, stdout)
	return r, cause, results, problem
}

// UnitsIn is Tests of units (all if nil) in shadow, a shadow copy of root
// with files set, with whether each unit passed: every units run of a tree
// goes through it (#593). It takes each named unit's stored result for the
// tree (Q88, #594) and runs only the rest; it stores each result its run
// reports. A rest that gives zero tests is gone: the stored results decide.
func UnitsIn(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, shadow string, units []lang.Unit) (r lang.Result, cause string, results map[lang.UnitID]bool, stdout []byte, problem string) {
	if c.Outcomes != nil && c.Outcomes.Root != root {
		c.Outcomes = nil // the store keys a run by the check's root: another root's tree is no key of it (#1295)
	}
	known, rest := storedResults(vcs, c, files, units)
	if len(known) > 0 {
		c.LogLine("store hit", "store", "tests", "hits", len(known), "runs", len(rest)) // the hit rate (#698)
		// FirstPass packages have no stored result (#418): they still run.
		if len(rest) == 0 && c.FirstPass == nil {
			return settled(known), "", known, nil, ""
		}
	}
	r, cause, stdout, problem = Tests(l, c, shadow, rest)
	results = l.UnitResults(stdout)
	putResults(vcs, c, files, results, cause)
	if len(known) == 0 {
		return r, cause, results, stdout, problem
	}
	merged := maps.Clone(known)
	maps.Copy(merged, results)
	if r == lang.Green || cause == "zero-tests" {
		r, cause = settled(merged), ""
	}
	return r, cause, merged, stdout, problem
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
		c.LogLine("package time", "package", pkg, "expected_ms", expected, "actual_ms", p.Elapsed.Milliseconds(),
			"result", result, "limit", c.handed[pkg].String())
	}
}

// UnitsMap is CoverageMap without telling a timeout apart.
func UnitsMap(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) (lang.CoverageMap, string) {
	m, _, problem := CoverageMap(vcs, l, c, root, files)
	return m, problem
}

// CoverageMap runs each test unit alone with coverage in a shadow copy of
// root (with files set) and returns the code each one ran. Any failure is
// one problem: the map is all or nothing; timedOut says the run was killed
// at the test timeout. The map is cached (#145): only the units the
// changes since the cached map may affect run again.
func CoverageMap(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) (m lang.CoverageMap, timedOut bool, problem string) {
	m, _, timedOut, problem = CoverageRun(vcs, l, c, root, files, nil, false)
	return m, timedOut, problem
}

// CoverageRun is CoverageMap that also runs units, every unit if all, in
// the same run as the map's stale units, each once (Q91, #548). ran are
// the units this run gave results for: their pass or fail is the tree's.
// A run killed at the test timeout is timedOut with a problem.
func CoverageRun(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, ran []lang.Unit, timedOut bool, problem string) {
	shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
	if problem != "" {
		return lang.CoverageMap{}, nil, false, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	m, _, ran, timedOut, problem = CoverageRunIn(vcs, l, c, root, shadow, files, units, all)
	return m, ran, timedOut, problem
}

// CoverageRunIn is CoverageRun in shadow, a copy of root with files set that
// no test ran in yet and that the caller removes. now is the tree it
// scanned there: ran's results are of that tree (#1767). The "coverage map"
// line's ms is this call's time, without the making of the copy.
func CoverageRunIn(vcs vcs.VCS, l lang.Language, c Config, root, shadow string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, now covcache.Tree, ran []lang.Unit, timedOut bool, problem string) {
	start := time.Now()
	now, err := covcache.Scan(vcs, shadow, l)
	if err != nil {
		return lang.CoverageMap{}, now, nil, false, "todd could not read the shadow copy (" + err.Error() + ")"
	}
	now.Environment = MapEnvironment(l, c, root) // another environment's map is stale (#967, #1786)
	cached, _ := covcache.Nearest(root, now)     // none yet: StaleThrough says every unit
	only := append([]lang.Unit(nil), units...)   // never the caller's array
	// The stale entries by cause, for the coverage map line (#1015).
	var causes []any
	if !all {
		stale, by, every := covcache.StaleWith(cached, now, shadow, Standing(vcs, l, c, root, files), Conversions(vcs, l, c, root, files)) // an unseen file through standing lines (#920)
		all = every
		only = append(only, stale...)
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_unseen", "by_decl", "by_conv", "whole_pkgs"} {
			if by[k] > 0 {
				causes = append(causes, k, by[k])
			}
		}
	}
	if !all && len(only) == 0 {
		m := covcache.Moved(cached.Map, cached.Tree, now)
		_ = covcache.Save(root, covcache.Cache{Tree: now, Map: m}) // the map of now: of HEAD if clean (#194)
		return m, now, nil, false, ""
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none.
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	werr, timedOut, err, cov, perr := CoverageUnits(l, c, only, shadow)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		problem = "todd could not build the coverage map (" + fmt.Sprint(err) + ")"
		c.LogLine("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", timedOut, "problem", problem}, causes...)...)
		return lang.CoverageMap{}, now, nil, timedOut, problem
	}
	ran = cov.Units
	passed := map[lang.UnitID]bool{}
	for _, u := range ran {
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	putResults(vcs, c, files, passed, "") // a pass is the tree's too (Q98); a failure may be a panic, which a units run tells
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		cov = covcache.Merge(covcache.Moved(covcache.Forget(cached.Map, only), cached.Tree, now), cov, whole...) // a data set gone leaves the map (#227)
	}
	_ = covcache.Save(root, covcache.Cache{Tree: now, Map: cov}) // no cache: the next map is built in full
	c.LogLine("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", len(ran), "total", len(cov.Units), "timed_out", false}, causes...)...)
	return cov, now, ran, false, ""
}

// CoverageUnits is the real run of a coverage map: it writes the files of
// the adapter's units command (l.Units) into shadow, runs it for only's
// units (every unit if nil) with coverage and parses the output. It reads
// no kept map and saves none.
func CoverageUnits(l lang.Language, c Config, only []lang.Unit, shadow string) (error, bool, error, lang.CoverageMap, error) {
	a := l.Units(c.TestTimeout, once(only))
	werr := WriteFiles(shadow, a.Files)
	stdout, _, timedOut, err := c.Run(shadow, c.TestTimeout, a.Argv)
	LogFailures(l, c.Exec, stdout)
	cov, perr := l.ParseUnits(stdout)
	return werr, timedOut, err, cov, perr
}

// once is units without repeats, in their order, and without a data set of
// a unit listed too (#816): that one runs it, by Forget's prefix rule. A
// package listed whole (test "") runs every unit of it.
func once(units []lang.Unit) []lang.Unit {
	listed := map[lang.UnitID]bool{}
	for _, u := range units {
		listed[lang.UnitID{u.Package, u.Test}] = true
	}
	var out []lang.Unit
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
func Tests(l lang.Language, c Config, dir string, units []lang.Unit) (r lang.Result, cause string, stdout []byte, problem string) {
	result, cause, stdout, err := RunTests(l, c, dir, units)
	var failed ErrTestCommand
	if errors.As(err, &failed) {
		return 0, "", nil, failed.Error() + ": check TODD_EXEC and that Docker or the toolchain runs"
	}
	if err != nil {
		return 0, "", nil, "todd could not run the tests (" + err.Error() + "): check that the toolchain is installed and on PATH"
	}
	return result, cause, stdout, ""
}

// RunTests runs the language's test command (only units unless nil),
// behind the exec prefix, from the project root and returns its result and
// stdout.
func RunTests(l lang.Language, c Config, root string, units []lang.Unit) (lang.Result, string, []byte, error) {
	argv := l.TestCommand(c.TestTimeout)
	if units != nil {
		argv = UnitsCommand(l, c, c.unitsLimit(), units)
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
