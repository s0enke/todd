package runner

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

type Config struct {
	Exec
	TestTimeout     time.Duration
	MutationTimeout time.Duration // the whole mutation run
	Deadline        time.Duration // the whole check (#82)
	Cache           string        // the outcome store's directory (#348); "" = in the user cache dir
	// Bad names each TODD_* time setting that is no duration; a check
	// denies at its start (#523).
	Bad error
	// Outcomes is the check's outcome cache; nil outside one.
	Outcomes *OutcomeCache
	// Base is the git tree-ish the check finds its changes against (#557):
	// HEAD for the hook and, until #280, for checkpoints.
	Base string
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
	})
}

// ConfigFrom builds the config from KEY=VALUE pairs as an env holds them
// (#174): TODD_* set the config (empty = default), every other pair goes
// to each command todd runs.
func ConfigFrom(kvs []string) Config {
	c := Config{TestTimeout: 5 * time.Minute, MutationTimeout: 4 * time.Minute, Deadline: 9 * time.Minute}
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
	Lang lang.Language
	Root string
	once sync.Once
	c    *outcomes.Check
}

// Start starts the cache; nil outside a check.
func (oc *OutcomeCache) Start(c Config) *outcomes.Check {
	if oc == nil {
		return nil
	}
	oc.once.Do(func() {
		oc.c = outcomes.Start(c.Cache, oc.Lang, outcomes.Run{Root: oc.Root, ExecPrefix: c.ExecPrefix, Env: c.Env}, func(argv []string) ([]byte, int, bool, error) {
			return c.Run(oc.Root, c.TestTimeout, argv)
		})
	})
	return oc.c
}

// Alone keeps other mutant runs out while a timed-out one runs again (#397).
var Alone sync.RWMutex

// RerunTimeout is run's result. A run that timed out may only have been
// slow under load, so it runs once more, alone, and that result stands
// (#397); a mutant that hangs times out again.
func RerunTimeout(run func() (lang.Result, string, map[[2]string]bool, string)) (lang.Result, string, map[[2]string]bool, string) {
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
func (c Config) Rerun(run func() (lang.Result, string, map[[2]string]bool, string)) (lang.Result, string, map[[2]string]bool, string) {
	if !c.Confirm {
		return RerunTimeout(run)
	}
	Alone.Lock()
	defer Alone.Unlock()
	return run()
}

// StoredUnits is the stored run of units with files set, if a check stored
// one (#349); a hit is logged as a stored run. A confirmation run takes
// none (Q89).
func StoredUnits(l lang.Language, c Config, set map[string]string, units []lang.Unit) (outcomes.Outcome, bool) {
	if c.Confirm {
		return outcomes.Outcome{}, false
	}
	o, ok := c.Outcomes.Start(c).Get(set, UnitsOutcomeCommand(l, c, units))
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
func UnitsOutcome(l lang.Language, c Config, root string, set map[string]string, units []lang.Unit) (outcomes.Outcome, string) {
	if o, ok := StoredUnits(l, c, set, units); ok {
		return o, ""
	}
	r, cause, results, problem := c.Rerun(func() (lang.Result, string, map[[2]string]bool, string) {
		return UnitsRun(l, c, root, set, units)
	})
	o := outcomes.Outcome{Result: r, Cause: cause, Units: results}
	c.Outcomes.Start(c).Put(set, UnitsOutcomeCommand(l, c, units), o)
	return o, problem
}

// UnitsResult is result.Of for only these test units, or all if nil,
// and whether each unit passed (#230).
func UnitsResult(l lang.Language, c Config, root string, files map[string]string, units []lang.Unit) (r lang.Result, results map[[2]string]bool, problem string) {
	r, _, results, problem = UnitsRun(l, c, root, files, units)
	return r, results, problem
}

// UnitsRun is UnitsResult with why a result is amber.
func UnitsRun(l lang.Language, c Config, root string, files map[string]string, units []lang.Unit) (r lang.Result, cause string, results map[[2]string]bool, problem string) {
	if !c.Until.IsZero() && !time.Now().Before(c.Until) { // killed at once, a run would only count as timed out (#330)
		return r, cause, results, "the check is past TODD_DEADLINE (" + c.Deadline.String() + ")"
	}
	shadow, problem := ShadowWith(root, files, VendorOf(l)...)
	if problem != "" {
		return r, cause, results, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	c.handed = map[string]time.Duration{}
	r, cause, results, stdout, problem := UnitsIn(l, c, root, files, shadow, units)
	logPackageTimes(l, c, units, stdout)
	return r, cause, results, problem
}

// UnitsIn is Tests of units (all if nil) in shadow, a shadow copy of root
// with files set, with whether each unit passed: every units run of a tree
// goes through it (#593). It takes each named unit's stored result for the
// tree (Q88, #594) and runs only the rest; it stores each result its run
// reports. A rest that gives zero tests is gone: the stored results decide.
func UnitsIn(l lang.Language, c Config, root string, files map[string]string, shadow string, units []lang.Unit) (r lang.Result, cause string, results map[[2]string]bool, stdout []byte, problem string) {
	known, rest := storedResults(c, files, units)
	if len(known) > 0 {
		c.LogLine("store hit", "store", "tests", "hits", len(known), "runs", len(rest)) // the hit rate (#698)
		if len(rest) == 0 {
			return settled(known), "", known, nil, ""
		}
	}
	r, cause, stdout, problem = Tests(l, c, shadow, rest)
	results = l.UnitResults(stdout)
	store := c.Outcomes.Start(c)
	for u, passed := range results { // Put drops a timed-out run's (Q74)
		store.Put(files, unitCommand(u), outcomes.Outcome{Result: settled(map[[2]string]bool{u: passed}), Cause: cause, Units: map[[2]string]bool{u: passed}})
	}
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

// storedResults are the stored results of units with files set (Q88), and
// the units without one: all of them outside a check, in a confirmation
// run (Q89), or for a whole package.
func storedResults(c Config, files map[string]string, units []lang.Unit) (known map[[2]string]bool, rest []lang.Unit) {
	store := c.Outcomes.Start(c)
	known = map[[2]string]bool{}
	rest = slices.DeleteFunc(slices.Clone(units), func(u lang.Unit) bool { // nil stays nil: all
		key := [2]string{u.Package, u.Test}
		o, _ := store.Get(files, unitCommand(key))
		passed, ok := o.Units[key]
		take := ok && !c.Confirm && u.Test != ""
		if take {
			known[key] = passed
		}
		return take
	})
	return known, rest
}

// unitCommand is a unit's key in the store: any run of the tree, the
// coverage run's too (Q98), gives the same result for it.
func unitCommand(u [2]string) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return append([]string{"tests"}, u[:]...) }
}

// settled is red if a unit failed, else green.
func settled(results map[[2]string]bool) lang.Result {
	for _, passed := range results {
		if !passed {
			return lang.Red
		}
	}
	return lang.Green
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
		if !untimed[pkg] {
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
func UnitsMap(l lang.Language, c Config, root string, files map[string]string) (lang.CoverageMap, string) {
	m, _, problem := CoverageMap(l, c, root, files)
	return m, problem
}

// CoverageMap runs each test unit alone with coverage in a shadow copy of
// root (with files set) and returns the code each one ran. Any failure is
// one problem: the map is all or nothing; timedOut says the run was killed
// at the test timeout. The map is cached (#145): only the units the
// changes since the cached map may affect run again.
func CoverageMap(l lang.Language, c Config, root string, files map[string]string) (m lang.CoverageMap, timedOut bool, problem string) {
	m, _, timedOut, problem = CoverageRun(l, c, root, files, nil, false)
	return m, timedOut, problem
}

// CoverageRun is CoverageMap that also runs units, every unit if all, in
// the same run as the map's stale units, each once (Q91, #548). ran are
// the units this run gave results for: their pass or fail is the tree's.
// A run killed at the test timeout is timedOut with a problem.
func CoverageRun(l lang.Language, c Config, root string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, ran []lang.Unit, timedOut bool, problem string) {
	shadow, problem := ShadowWith(root, files, VendorOf(l)...)
	if problem != "" {
		return lang.CoverageMap{}, nil, false, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	now, err := covcache.Scan(shadow, l)
	if err != nil {
		return lang.CoverageMap{}, nil, false, "todd could not read the shadow copy (" + err.Error() + ")"
	}
	cached, _ := covcache.Nearest(root, now)   // none yet: Stale says every unit
	only := append([]lang.Unit(nil), units...) // never the caller's array
	if !all {
		stale, every := covcache.Stale(cached, now)
		all = every
		only = append(only, stale...)
	}
	if !all && len(only) == 0 {
		m := covcache.Moved(cached.Map, cached.Tree, now)
		_ = covcache.Save(root, covcache.Cache{Tree: now, Map: m}) // the map of now: of HEAD if clean (#194)
		return m, nil, false, ""
	}
	if all {
		only = nil
	}
	a := l.Units(c.TestTimeout, once(only))
	werr := WriteFiles(shadow, a.Files)
	stdout, _, timedOut, err := c.Run(shadow, c.TestTimeout, a.Argv)
	cov, perr := l.ParseUnits(stdout)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		return lang.CoverageMap{}, nil, timedOut, "todd could not build the coverage map (" + fmt.Sprint(err) + ")"
	}
	ran = cov.Units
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
	return cov, ran, false, ""
}

// once is units without repeats, in their order.
func once(units []lang.Unit) []lang.Unit {
	var out []lang.Unit
	seen := map[[2]string]bool{}
	for _, u := range units {
		if k := [2]string{u.Package, u.Test}; !seen[k] {
			seen[k] = true
			out = append(out, u)
		}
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
