// Command passone runs a todd pass-one plan (#1090): it builds each listed
// mutant from the overlay todd's core wrote and runs the plan's tests
// against it, then writes the mutago report it built to
// .todd-passone/report.json. A problem (an unusable input)
// goes to stderr with a non-zero exit, so the report is the run's alone. todd
// embeds it and runs it in a shadow copy from the module root. Stdlib only: it
// compiles in the user's project.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// mutant is one entry of the plan todd wrote: the mutant by its 1-based
// number, its tests, the -run patterns it runs by (#1148; empty: all the
// package's tests), and its limit.
type mutant struct {
	N       int      `json:"n"`
	ID      string   `json:"mutant"`
	Tests   []string `json:"tests"`
	Runs    []string `json:"runs"`
	LimitMs int64    `json:"limit_ms"`
	// CPULimitMs is the mutant's CPU limit, zero: none (#1047). todd's plan
	// carries it from the tests' CPU times in the map (#1439).
	CPULimitMs int64 `json:"cpu_limit_ms"`
	// Pkg is the mutant's own package, when it is not the tested one (#1148).
	Pkg string `json:"pkg,omitempty"`
	// ChildRuns are the -run patterns of its tests that reach it through a
	// child process (#1740), which Runs leaves out: they run in the copy of
	// the tree. With them, an empty Runs is no test.
	ChildRuns []string `json:"child_runs"`
	// idleCutMs is when a run of it is asked for the idle cut (#1918): its
	// planned wall limit, set by the queue when it widens LimitMs. Zero: never.
	idleCutMs int64
}

// entry is one mutago listing entry, kept as raw JSON so every field it
// carries (its diff, location and checksum, which todd's Resolve reads and
// matches on) survives verbatim into the report, rather than through a
// hand-copied struct that drops the rest. Only its id is decoded, to index it.
type entry = json.RawMessage

// report is mutago's report shape, with its lowercase keys so todd's Resolve
// updates the lists in place (doc["killed"]); an empty list is left out, as
// mutago leaves it out.
type report struct {
	Killed     []entry `json:"killed,omitempty"`
	Escaped    []entry `json:"escaped,omitempty"`
	NotCovered []entry `json:"notCovered,omitempty"`
	Errored    []entry `json:"errored,omitempty"`
	// TimedOut are the mutants that timed out in a deferred run's queue
	// (#1427), for todd to rerun alone. mutago omits it.
	TimedOut []entry `json:"timedOut,omitempty"`
	// Reruns is how many mutants the helper reran alone after the queue
	// (#1092); todd logs it per package. mutago's own report omits it, and
	// todd's report parse ignores it, so the wrapper path is unchanged.
	Reruns int `json:"reruns,omitempty"`
	// CPULimited is how many mutants their CPU limit ended (#1047), each a
	// detection without a rerun alone; todd logs it. mutago omits it.
	CPULimited int `json:"cpuLimited,omitempty"`
	// OwnBuilds is how many mutants fell back to their own overlay build on the
	// one-build path because the planner could not switch them (#1118);
	// WholeFallback is set when the one build failed and every mutant fell back
	// to its own build. todd logs both per package; mutago omits them.
	OwnBuilds     int  `json:"ownBuilds,omitempty"`
	WholeFallback bool `json:"wholeFallback,omitempty"`
	// WholeFallbackOutput is the first lines of that failed build's output, the
	// compiler's diagnostics as it printed them (#1266); todd logs them.
	WholeFallbackOutput []string `json:"wholeFallbackOutput,omitempty"`
	// OwnBuildMutants are those mutants, each with its listing entry and the
	// kind of its fallback (#1165); todd logs each. mutago omits it.
	OwnBuildMutants []ownBuild `json:"ownBuildMutants,omitempty"`
	// TypeCheckRemoved is how many mutants the type check took out of the switch,
	// left out of the report without a build (#1119); todd logs it per package.
	TypeCheckRemoved int `json:"typeCheckRemoved,omitempty"`
	// TypeCheckRemovedMutants are the listing entries of those mutants, carried
	// verbatim so todd logs each by its file, line and mutator (#1119);
	// TypeCheckMs is the wall time of the type check. mutago omits both.
	TypeCheckRemovedMutants []entry `json:"typeCheckRemovedMutants,omitempty"`
	TypeCheckMs             int64   `json:"typeCheckMs,omitempty"`
	// TypeCheckProblem is set when the type check could not run (the package will
	// not list), so todd logs the error on the pass 1 stats line rather than the
	// check silently removing none (#1119). mutago omits it.
	TypeCheckProblem string `json:"typeCheckProblem,omitempty"`
	// VetViews is how many vet views of a one build that compiled the helper
	// vetted (#1276), and VetMs the wall time of all its vet runs: the views'
	// and, when the one build failed, the failed build's (#1272). todd logs
	// both. mutago omits them.
	VetViews int   `json:"vetViews,omitempty"`
	VetMs    int64 `json:"vetMs,omitempty"`
	// VetFindings counts those vet runs' findings in switched files by
	// analyzer (#1276); todd logs it. mutago omits it.
	VetFindings map[string]int `json:"vetFindings,omitempty"`
	// CaughtBy is the top-level test that caught each mutant, by the mutant's
	// ID (#2134): the last that failed. A mutant has none if a panic or
	// a limit ended its run, or an exit before any test failed. mutago omits it.
	CaughtBy map[string]string `json:"caughtBy,omitempty"`
	// Reads is what the runs of each mutant read, by the mutant's ID (#2068).
	// A mutant has none if one of its runs left no record. mutago omits it.
	Reads map[string]*reads `json:"reads,omitempty"`
}

// outcome is a mutant run's result, read from its process state: whether it
// exited on its own and with what code, whether a signal ended it, and
// whether todd's limit timed it out: the wall limit (timedOut) or the CPU
// limit (cpuLimited, #1047). idleCut: todd cut it at its planned wall limit, as
// it had used almost no CPU time (#1918). untold: a failure of todd's own
// ended it (#2068).
type outcome struct {
	exited     bool
	code       int
	signaled   bool
	timedOut   bool
	cpuLimited bool
	idleCut    bool
	untold     bool
}

// runner is the steps run needs, as fields so a test fakes them: a run of one
// mutant from its own overlay build returning its verdict, and the one-build
// path (#1118) — a single build of the package with every switchable mutant
// folded in, then a run of one switched mutant against that binary.
//
// typeCheck type-checks the switched package first and returns the mutants
// whose branch does not compile (#1119), and a problem when it could not run;
// run leaves the removed mutants out of the report without a build and does not
// hand them to the one build. A nil typeCheck removes none, the pre-#1119 path.
// oneBuildKinds switches the remaining mutants into the package and builds it
// once; it returns the kind of each mutant that fell back to its own build
// (#1165), a mutant of the plan it names no kind for was switched, and whether
// the build failed (every mutant then falls back). With neither it nor
// oneBuildOutput, run is on the pre-#1118 path: no switch, every mutant built
// on its own. switched runs one switched mutant against the one build,
// selected by TODD_MUTANT.
type runner struct {
	mutant        func(m mutant, e entry, pkg string) string
	typeCheck     func(plan []mutant, pkg string) (map[int]bool, string)
	oneBuildKinds func(plan []mutant, pkg string) (fell map[int]fallbackKind, failed bool)
	// oneBuildOutput is oneBuildKinds with the build's output, empty when it
	// built (#1266).
	oneBuildOutput func(plan []mutant, pkg string) (fell map[int]fallbackKind, output string)
	// vetStats is how many vet views the one build's vet ran on and the wall
	// time of all its vet runs (#1276); nil vetted none.
	vetStats func() (views int, ms int64)
	// vetFindings is those vet runs' findings by analyzer (#1276); nil
	// counted none.
	vetFindings func() map[string]int
	// caughtBy is the test that caught each mutant so far, by the mutant's ID
	// (#2134); nil names none.
	caughtBy func() map[string]string
	// reads is what the runs of each mutant read so far, by the mutant's ID
	// (#2068); a mutant without a record is absent. Nil records none.
	reads    func() map[string]*reads
	switched func(m mutant, pkg string) string
	// tree makes the copy of the tree with the switched sources on its disk
	// (#1740), for the tests of plan's mutants that reach them through a child
	// process, and runs those tests there with no mutant; a non-empty return
	// is why the copy is of no use. child runs those tests of one switched
	// mutant in it.
	tree  func(plan []mutant, pkg string) (problem string)
	child func(m mutant, pkg string) string
	// progress takes each progress line of the run as it goes (#1344), so
	// a run cut off midway still shows where its time went; nil takes none.
	// split is the build and test ms of the mutants' runs so far.
	progress func(line map[string]any)
	split    func() (buildMs, testMs int64)
	// used is the wall and CPU ms of the test runs of the mutant numbered n
	// since it was last asked (#1499), for its progress line; nil: the line
	// names no mutant.
	used func(n int) (wallMs, cpuMs int64)
	// idleCut is whether the idle cut ended a test run of the mutant numbered
	// n since it was last asked (#1918), for its progress line; nil: none.
	idleCut func(n int) bool
	// verdict takes each mutant's final verdict as run has it (#1732):
	// removed, killed or escaped, with its listing entry, so a run cut off
	// midway keeps the verdicts it found; nil takes none.
	verdict func(v string, e entry)
	// reruns is what becomes of a mutant that timed out in the queue: ""
	// reruns it alone after the queue (#1092); "defer" lists it as timed out
	// for todd to rerun once no other package runs; "alone" is that rerun,
	// where a timeout is a detection (Q77, #1427).
	reruns string
}

// ownBuild is a mutant that fell back to its own build, by its listing entry
// and the kind of its fallback (#1165).
type ownBuild struct {
	Entry entry        `json:"entry"`
	Kind  fallbackKind `json:"kind"`
}

// verdict is mutago's category for a mutant run's outcome: a test binary that
// exited 0 escaped, one that exited non-zero killed, one that todd's limit
// timed out or that the idle cut ended (#1918) is timedout (the helper reruns
// it alone, #1092), one its CPU limit ended is cpulimit (killed without a
// rerun, #1047), and one that did not exit for another reason errored, whether
// a signal ended it or it never started, so its run told nothing. One that a
// failure of todd's own ended is untold (#2068): run says what becomes of it.
func verdict(o outcome) string {
	switch {
	case o.untold:
		return "untold"
	case o.timedOut || o.idleCut:
		return "timedout"
	case o.cpuLimited:
		return "cpulimit"
	case !o.exited:
		return "errored"
	case o.code == 0:
		return "escaped"
	default:
		return "killed"
	}
}

// assemble is mutago's report for plan, each mutant by its verdict, with its
// listing entry; a skipped mutant (one that does not compile) is left out.
func assemble(plan []mutant, byID map[string]entry, verdicts []string) report {
	var r report
	for i, m := range plan {
		e := byID[m.ID]
		switch verdicts[i] {
		case "killed", "cpulimit": // a spin, at any load: no rerun (#1047)
			r.Killed = append(r.Killed, e)
		case "escaped":
			r.Escaped = append(r.Escaped, e)
		case "errored":
			r.Errored = append(r.Errored, e)
		case "timedout": // deferred to todd's rerun alone (#1427)
			r.TimedOut = append(r.TimedOut, e)
		}
	}
	return r
}

// run runs each mutant against its tests and assembles the report.
func run(plan []mutant, listing []entry, pkg string, workers int, rr runner) (report, string) {
	if rr.progress != nil {
		rr.progress(map[string]any{"event": "start", "mutants": len(plan)})
	}
	byID := map[string]entry{}
	for _, e := range listing {
		var id struct{ ID string }
		_ = json.Unmarshal(e, &id)
		byID[id.ID] = e
	}
	// The type check (#1119): a mutant whose switched branch does not compile is
	// left out of the report without a build, as a mutant that fails to build is
	// on the old path, so run does not hand it to the one build.
	var removed map[int]bool
	var typeCheckProblem string
	start := time.Now()
	if rr.typeCheck != nil {
		removed, typeCheckProblem = rr.typeCheck(plan, pkg)
	}
	typeCheckMs := time.Since(start).Milliseconds()
	resolve := func(m mutant, v string) { // a final verdict (#1732)
		switch {
		case rr.verdict == nil:
		case v == "killed" || v == "cpulimit":
			rr.verdict("killed", byID[m.ID])
		case v == "escaped" || v == "removed":
			rr.verdict(v, byID[m.ID])
		}
	}
	for _, m := range plan {
		if removed[m.N] {
			resolve(m, "removed")
		}
	}
	var buildPlan []mutant
	for _, m := range plan {
		if !removed[m.N] {
			buildPlan = append(buildPlan, m)
		}
	}
	// The one-build path (#1118): one build of the package with the switchable
	// mutants folded in, then each switched mutant runs against that binary. A
	// mutant the build did not fold in, and every mutant if the build failed,
	// falls back to its own overlay build.
	var switched map[int]bool
	var fell map[int]fallbackKind
	var buildFailed bool
	var buildOutput string
	kinds := rr.oneBuildKinds
	if rr.oneBuildOutput != nil {
		kinds = func(plan []mutant, pkg string) (map[int]fallbackKind, bool) {
			f, out := rr.oneBuildOutput(plan, pkg)
			buildOutput = out
			return f, out != ""
		}
	}
	if kinds != nil {
		buildStart := time.Now()
		fell, buildFailed = kinds(buildPlan, pkg)
		buildMs := time.Since(buildStart).Milliseconds()
		switched = map[int]bool{}
		for _, m := range buildPlan {
			if _, ok := fell[m.N]; !ok {
				switched[m.N] = true
			}
		}
		if rr.progress != nil {
			rr.progress(map[string]any{"event": "build", "switched": len(switched), "own": len(buildPlan) - len(switched), "failed": buildFailed, "ms": buildMs})
		}
	}
	// The copy of the tree (#1740), for the switched mutants a test reaches
	// through a child process. One that is not in it, or a copy that is of no
	// use, tells nothing of the child: errored, so todd runs the mutant itself.
	var treePlan []mutant
	inTree := map[int]bool{}
	for _, m := range buildPlan {
		if !buildFailed && switched[m.N] && len(m.ChildRuns) != 0 {
			treePlan = append(treePlan, m)
			inTree[m.N] = true
		}
	}
	if treePlan != nil && rr.tree(treePlan, pkg) != "" {
		inTree = nil
	}
	// withChild is m's verdict from its in-process tests, by inProcess, and,
	// when they miss it, from those that reach it through a child process.
	withChild := func(m mutant, inProcess func(m mutant, e entry, pkg string) string) string {
		if len(m.ChildRuns) == 0 {
			return inProcess(m, byID[m.ID], pkg)
		}
		if len(m.Runs) != 0 {
			if v := inProcess(m, byID[m.ID], pkg); v != "escaped" {
				return v
			}
		}
		if !inTree[m.N] {
			return "errored"
		}
		return rr.child(m, pkg)
	}
	runMutant := func(m mutant) string {
		if removed[m.N] {
			return "skipped"
		}
		if !buildFailed && switched[m.N] {
			return withChild(m, func(m mutant, _ entry, pkg string) string { return rr.switched(m, pkg) })
		}
		return withChild(m, rr.mutant)
	}
	// ran is the progress line of event for m, which ran under its wall limit
	// (#1499).
	ran := func(event string, done int, m mutant) map[string]any {
		buildMs, testMs := rr.split()
		line := map[string]any{"event": event, "done": done, "buildMs": buildMs, "testMs": testMs}
		if rr.used != nil {
			line["mutant"], line["limitMs"] = m.ID, m.LimitMs
			line["wallMs"], line["cpuMs"] = rr.used(m.N)
		}
		if rr.idleCut != nil && rr.idleCut(m.N) {
			line["idleCut"] = true
		}
		return line
	}
	verdicts := make([]string, len(plan))
	var mu sync.Mutex
	done := 0
	// Under a CPU limit (#1047), a mutant's wall limit widens 4× in the queue,
	// as load stretches the wall time but not the CPU time; a rerun alone keeps
	// the planned one (#1741). A run that is idle at the planned limit is not
	// slow from load, so it is cut there (#1918).
	parallel(len(plan), workers, func(i int) {
		m := plan[i]
		if m.CPULimitMs != 0 && rr.reruns != "alone" { // runs beside it stretch its wall time (#1741)
			m.idleCutMs = m.LimitMs
			m.LimitMs *= 4
		}
		verdicts[i] = runMutant(m)
		mu.Lock()
		defer mu.Unlock()
		resolve(m, verdicts[i])
		if rr.progress == nil {
			return
		}
		done++
		rr.progress(ran("progress", done, m))
	})
	// A mutant that timed out in the queue reruns alone, in sequence, after the
	// queue drains (#1092): one slow only under load passes now, one that hangs
	// even alone times out again and is a detection (Q77, Q109). A rerun that
	// fails is a kill; only a clean pass is a survival.
	// Deferred, the timeouts stay for todd's rerun alone (#1427); alone, this
	// is that rerun, and a timeout is a hang (Q77).
	reruns := 0
	for i := range plan {
		if verdicts[i] != "timedout" || rr.reruns == "defer" {
			continue
		}
		if rr.reruns == "alone" {
			verdicts[i] = "killed"
			resolve(plan[i], verdicts[i])
			continue
		}
		reruns++
		if v := withChild(plan[i], rr.mutant); v == "timedout" {
			verdicts[i] = "killed"
		} else {
			verdicts[i] = v
		}
		resolve(plan[i], verdicts[i])
		if rr.progress != nil {
			rr.progress(ran("rerun", reruns, plan[i]))
		}
	}
	// todd reruns an errored mutant, but not after a run alone: Resolve takes an
	// errored one there for a second timeout, a detection (Q77). So an untold
	// one is in no list of that report, and todd fails closed (#2068).
	for i, v := range verdicts {
		if v == "untold" && rr.reruns != "alone" {
			verdicts[i] = "errored"
		}
	}
	rep := assemble(plan, byID, verdicts)
	rep.Reruns = reruns
	for _, v := range verdicts {
		if v == "cpulimit" {
			rep.CPULimited++
		}
	}
	rep.TypeCheckRemoved = len(removed)
	rep.TypeCheckMs = typeCheckMs
	rep.TypeCheckProblem = typeCheckProblem
	if rr.vetStats != nil {
		rep.VetViews, rep.VetMs = rr.vetStats()
	}
	if rr.vetFindings != nil {
		rep.VetFindings = rr.vetFindings()
	}
	if rr.caughtBy != nil {
		rep.CaughtBy = rr.caughtBy()
	}
	if rr.reads != nil {
		rep.Reads = map[string]*reads{}
		taken := rr.reads()
		for i, m := range plan { // todd reruns the others, or a limit ended them
			if r := taken[m.ID]; r != nil && (verdicts[i] == "killed" || verdicts[i] == "escaped") {
				rep.Reads[m.ID] = r
			}
		}
	}
	// The removed mutants' listing entries, in plan order, so todd logs each by
	// its file, line and mutator (#1119).
	for _, m := range plan {
		if removed[m.N] {
			rep.TypeCheckRemovedMutants = append(rep.TypeCheckRemovedMutants, byID[m.ID])
		}
	}
	// The one-build stats (#1118): a failed one build is a whole-package
	// fallback; otherwise each mutant the build did not fold in, and that the
	// type check did not remove (#1119), was an own-build fallback. Without a
	// one build, the pre-#1118 path neither switches nor falls back, so both
	// stay zero.
	if buildFailed {
		rep.WholeFallback = true
		if buildOutput != "" {
			rep.WholeFallbackOutput = firstLines(buildOutput, 10)
		}
	} else if switched != nil {
		for _, m := range plan {
			if !removed[m.N] && !switched[m.N] {
				rep.OwnBuilds++
				rep.OwnBuildMutants = append(rep.OwnBuildMutants, ownBuild{byID[m.ID], fell[m.N]})
			}
		}
	}
	return rep, ""
}

// runBin runs bin in dir under the limit with env added to its environment,
// killing the whole process group if the limit passes, and reads the outcome
// from the process's final state: a binary that never starts is the zero
// outcome.
func runBin(dir string, limit time.Duration, env []string, bin string, args ...string) outcome {
	return runBinCPU(dir, limit, 0, env, bin, args...)
}

// runBinCPU is runBin with a CPU limit as well (#1047), unless cpu is zero:
// sh sets it with ulimit -t, rounded up to whole seconds, then execs the
// binary, so the process state read is the binary's own. A run the CPU limit
// ended was signaled before the wall limit, with the kernel's count of its
// CPU time (user + sys) at the budget: that is cpuLimited, a spin at any
// load. A signal below the budget (the OOM killer) stays a plain signal, and
// so does a ulimit that fails, as sh then kills itself before the binary
// runs.
func runBinCPU(dir string, limit, cpu time.Duration, env []string, bin string, args ...string) outcome {
	o, _ := runBinUsed(dir, limit, cpu, env, bin, args...)
	return o
}

// runBinUsed is runBinCPU with the run's CPU time (user + sys) as well
// (#1499). It counts the binary and the children it reaped: a child that a
// limit's kill ended, or that outlived the binary, is not in it.
func runBinUsed(dir string, limit, cpu time.Duration, env []string, bin string, args ...string) (o outcome, used time.Duration) {
	return runBinIdle(dir, limit, 0, cpu, nil, env, bin, args...)
}

// runBinIdle is runBinUsed with the idle cut (#1918), unless idleAt is zero:
// when idleAt ends, it takes the CPU time of the run's process from reading,
// and an idle run ends there.
func runBinIdle(dir string, limit, idleAt, cpu time.Duration, reading func(pid int) (time.Duration, bool), env []string, bin string, args ...string) (o outcome, used time.Duration) {
	return runBinTo(nil, dir, limit, idleAt, cpu, reading, env, bin, args...)
}

// runBinTo is runBinIdle with the binary's standard output in out, unless out
// is nil (#2134). It is a file, as a child process that outlives the binary
// would hold a pipe open.
func runBinTo(out *os.File, dir string, limit, idleAt, cpu time.Duration, reading func(pid int) (time.Duration, bool), env []string, bin string, args ...string) (o outcome, used time.Duration) {
	var budget time.Duration
	if cpu != 0 {
		secs := cpuSeconds(cpu)
		budget = time.Duration(secs) * time.Second
		args = append([]string{"-c", `ulimit -t "$0" || kill -KILL $$; exec "$@"`, strconv.Itoa(secs), bin}, args...)
		bin = "sh"
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if out != nil {
		cmd.Stdout = out
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if cmd.Start() == nil {
		if idleAt != 0 {
			cut := time.AfterFunc(idleAt, func() {
				if idle(reading(cmd.Process.Pid)) {
					cancel() // kills the group; does nothing once the run ended
				}
			})
			defer cut.Stop()
		}
		_ = cmd.Wait()
	}
	if cmd.ProcessState == nil {
		return
	}
	ps := cmd.ProcessState
	ws := ps.Sys().(syscall.WaitStatus)
	limited := ctx.Err() // read once: a late cut must not split the outcome
	used = ps.UserTime() + ps.SystemTime()
	return outcome{
		exited:     ps.Exited(),
		code:       ps.ExitCode(),
		signaled:   ws.Signaled(),
		timedOut:   limited == context.DeadlineExceeded,
		cpuLimited: cpu != 0 && ws.Signaled() && limited == nil && spent(used, budget),
		idleCut:    limited == context.Canceled,
	}, used
}

// outputCap is the largest output of a test run that the helper keeps (#2134):
// far more than tests print, and small on a disk.
const outputCap = 16 << 20

// failedIn is run with a file at path for the output of a test binary in the
// test2json mode, and the test that failed last in it (#2134). The test is
// empty unless the binary exited with 1, its code when tests failed: a panic
// and a signal have others. It is also empty when a limit ended the run, when
// the file does not open (run then gets nil) or when the output was larger
// than limit. The file leaves its folder at once, so none stays.
func failedIn(path string, limit int64, run func(out *os.File) outcome) (o outcome, test string) {
	out, _ := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC|os.O_APPEND, 0o600) // nil has no size: bounded counts it as too large
	_ = os.Remove(path)
	stop := bounded(out, limit)
	o = run(out)
	if over := stop(); !over && o.code == 1 && verdict(o) == "killed" { // a binary can exit with 1 just at a limit
		test = failedTest(io.NewSectionReader(out, 0, limit)) // reads from the start, whatever the binary's children still add
	}
	_ = out.Close()
	return o, test
}

// bounded empties out each time it is larger than limit, until stop, which
// says whether it ever was (#2134): a test that prints without end must not
// fill the disk, where it would make the tests of other mutants fail. The
// binary runs on, so its verdict stays its own; out is open for appending, so
// it writes on from the start. A size that cannot be read counts as larger.
func bounded(out *os.File, limit int64) (stop func() bool) {
	over := false
	check := func() {
		if info, err := out.Stat(); err != nil || info.Size() > limit {
			over = true
			_ = out.Truncate(0)
		}
	}
	done, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		for {
			select {
			case <-time.After(time.Millisecond):
				check()
			case <-done:
				check()
				return
			}
		}
	}()
	return func() bool {
		close(done)
		<-ended
		return over
	}
}

// failedTest is the top-level test of the last fail event that Go's test2json
// tool makes of out (#2134), empty when there is none or when the tool fails.
// The last one, because a test can forward the marked output of another run:
// its own fail event comes after that. The event of the whole binary has no
// test.
func failedTest(out io.Reader) (test string) {
	cmd := exec.Command("go", "tool", "test2json")
	cmd.Stdin = out
	b, err := cmd.Output()
	if err != nil {
		return ""
	}
	for events := json.NewDecoder(bytes.NewReader(b)); ; {
		var e struct{ Action, Test string }
		if events.Decode(&e) != nil {
			return test // no more events
		}
		if e.Action == "fail" && e.Test != "" {
			test, _, _ = strings.Cut(e.Test, "/")
		}
	}
}

// idle is the rule of the idle cut (#1918): a run that has used under 1 s of
// CPU time at its planned wall limit is not slow from load, so it is cut. With
// no reading (ok false) it is kept. 1 s is a round number for almost no CPU
// (Q146).
func idle(used time.Duration, ok bool) bool {
	return ok && used < time.Second
}

// cpuTime is the CPU time (user + sys) the process pid has used so far, with
// that of the children it reaped, from Linux's /proc (#1918). ok is false when
// there is no reading: the process is gone, or the system has no /proc.
func cpuTime(pid int) (used time.Duration, ok bool) {
	stat, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	return statCPU(string(stat)) // a failed read is an empty line: no reading
}

// statCPU reads cpuTime from a /proc/<pid>/stat line: utime, stime, cutime and
// cstime, its fields 14 to 17, in ticks of 10 ms (USER_HZ, 100 on each Linux
// that Go runs on). Field 2 is the process name in brackets, which can hold
// spaces and brackets, so the fields count from the last bracket on.
func statCPU(stat string) (used time.Duration, ok bool) {
	fields := strings.Fields(stat[strings.LastIndexByte(stat, ')')+1:]) // from field 3 on
	if len(fields) < 15 {
		return 0, false
	}
	for _, f := range fields[11:15] {
		ticks, err := strconv.Atoi(f)
		if err != nil {
			return 0, false
		}
		used += time.Duration(ticks) * 10 * time.Millisecond
	}
	return used, true
}

// cpuRun is run with m's CPU limit (#1047), in the shape patternRun takes.
func cpuRun(m mutant, run func(dir string, limit, cpu time.Duration, env []string, bin string, args ...string) outcome) func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome {
	return func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome {
		return run(dir, limit, time.Duration(m.CPULimitMs)*time.Millisecond, env, bin, args...)
	}
}

// spent: a run's CPU time used spent its budget (#1047). The kernel ends
// the run at the limit, but the CPU time the process state reads can fall a
// little short of it (measured: under a second of wall time for a 1 s
// budget), so a second below the budget still counts.
func spent(used, budget time.Duration) bool {
	return used >= budget-time.Second
}

// cpuSeconds is a CPU limit rounded up to the whole seconds ulimit -t takes
// (#1047).
func cpuSeconds(cpu time.Duration) int {
	return int((cpu + time.Second - 1) / time.Second)
}

// parallel runs f for each of n items, at most workers at once: a slot in
// the semaphore is a running worker, so the (workers+1)th item waits for one
// to finish.
func parallel(n, workers int, f func(i int)) {
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			f(i)
		}(i)
	}
	wg.Wait()
}

// config is what todd wrote for the helper: the package to mutate and how
// many mutants to run at once.
type config struct {
	Pkg     string
	Workers int
	// Reruns is runner.reruns: what becomes of a mutant that timed out in
	// the queue (#1427).
	Reruns string
	// CheckOnly: type-check the mutants, build and run none (#2130).
	CheckOnly bool
}

// load reads JSON todd wrote into v; a missing file reads as empty, so the
// unmarshal of a missing or corrupt input is the error, to surface rather than
// pass vacuously.
func load(path string, v any) error {
	b, _ := os.ReadFile(path)
	return json.Unmarshal(b, v)
}

// inputs reads the config, plan and listing todd wrote under .todd-passone, or
// a problem: an unreadable or corrupt input, or a worker count below one (which
// would wedge the pool), so the helper reports it rather than running a vacuous
// or deadlocked plan.
func inputs() (config, []mutant, []entry, string) {
	var cfg config
	var plan []mutant
	var listing []entry
	for _, in := range []struct {
		path string
		v    any
	}{
		{".todd-passone/config.json", &cfg},
		{".todd-passone/plan.json", &plan},
		{".todd-passone/listing.json", &listing},
	} {
		if err := load(in.path, in.v); err != nil {
			return cfg, plan, listing, "todd: " + err.Error()
		}
	}
	if cfg.Workers < 1 {
		return cfg, plan, listing, "todd: config.json has " + strconv.Itoa(cfg.Workers) + " workers, want at least one"
	}
	return cfg, plan, listing, ""
}

// logProgress adds line to the run's progress file under root (#1344).
func logProgress(root string, line map[string]any) {
	b, _ := json.Marshal(line)
	f, _ := os.OpenFile(filepath.Join(root, ".todd-passone", "progress.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	_, _ = f.Write(append(b, '\n'))
	_ = f.Close()
}

// realRunner wires run's steps to the toolchain: a per-mutant build from its
// overlay (under root) then a run of the built binary under the mutant's
// limit.
func realRunner(root string) runner {
	var views int
	var vetMs int64
	analyzers := map[string]int{}
	// The build and test ms of the mutants' runs so far (#1344).
	var mu sync.Mutex
	var buildMs, testMs int64
	timed := func(ms *int64, start time.Time) {
		mu.Lock()
		defer mu.Unlock()
		*ms += time.Since(start).Milliseconds()
	}
	// The wall and CPU time of each mutant's test runs since used was last
	// asked for it (#1499), and whether the idle cut ended the last of them
	// (#1918), and the test that failed last in it (#2134); metered is
	// runBinTo, cut when idle at m's cut point, that adds a run of m to them.
	type times struct{ wall, cpu time.Duration }
	runs := map[int]times{}
	cuts := map[int]bool{}
	names := map[string]string{}
	// What the runs of each mutant read so far (#2068); nil: one of them left
	// no record. The first build or run asks how the binaries log it.
	log := sync.OnceValue(func() readLog { return readLogOf(root) })
	records := map[string]*reads{}
	metered := func(m mutant) func(dir string, limit, cpu time.Duration, env []string, bin string, args ...string) outcome {
		idleAt := time.Duration(m.idleCutMs) * time.Millisecond
		return func(dir string, limit, cpu time.Duration, env []string, bin string, args ...string) outcome {
			var wall, used time.Duration
			l := log()
			var logs string // this run's own folder; none: no record
			if l.Overlay != nil {
				// Outside the tree: a test of another mutant can walk it meanwhile.
				logs, _ = os.MkdirTemp("", "todd-reads-")
			}
			if logs != "" {
				defer func() { _ = os.RemoveAll(logs) }() // a package can have more than a thousand runs
				env = append(slices.Clip(env), "TODD_READS="+filepath.Join(logs, "r"))
			}
			o, test := failedIn(filepath.Join(root, ".todd-passone", "out-"+strconv.Itoa(m.N)), outputCap, func(out *os.File) (o outcome) {
				start := time.Now()
				o, used = runBinTo(out, dir, limit, idleAt, cpu, cpuTime, env, bin, args...)
				wall = time.Since(start)
				return o
			})
			if strconv.Itoa(o.code) == l.LostExit {
				o = outcome{untold: true} // no test ended it: it could not write its log
			}
			var read *reads
			if logs != "" {
				read = l.taken(o, test, logs, dir, root)
			}
			mu.Lock()
			defer mu.Unlock()
			if earlier, ran := records[m.ID]; ran {
				read = joined(earlier, read)
			}
			records[m.ID] = read
			sum := runs[m.N]
			runs[m.N] = times{sum.wall + wall, sum.cpu + used}
			cuts[m.N] = o.idleCut // a cut ends m's runs, so the last tells
			delete(names, m.ID)   // as does a failed test
			if test != "" {
				names[m.ID] = test
			}
			return o
		}
	}
	// The verdicts as run has them (#1732), afresh: no verdict of an earlier
	// run. The helper holds the file open until it ends.
	verdicts, _ := os.Create(filepath.Join(root, ".todd-passone", "verdicts.jsonl"))
	return runner{
		idleCut: func(n int) bool {
			mu.Lock()
			defer mu.Unlock()
			cut := cuts[n]
			delete(cuts, n)
			return cut
		},
		verdict: func(v string, e entry) {
			var id struct{ ID string }
			_ = json.Unmarshal(e, &id)
			mu.Lock()
			defer mu.Unlock()
			b, _ := json.Marshal(struct {
				Verdict string `json:"verdict"`
				Entry   entry  `json:"entry"`
				Test    string `json:"test,omitempty"` // that caught it (#2134)
			}{v, e, names[id.ID]})
			_, _ = verdicts.Write(append(b, '\n')) // one whole line per write
		},
		mutant: func(m mutant, _ entry, pkg string) string {
			n := strconv.Itoa(m.N)
			overlay := filepath.Join(root, ".todd-passone", "overlays", n+".json")
			if _, err := os.Stat(overlay); err != nil {
				return "errored"
			}
			out := filepath.Join(root, ".todd-passone", "bin", n)
			start := time.Now()
			problem, own := log().build("", pkg, overlay, out)
			timed(&buildMs, start)
			if own {
				return "untold" // it tells nothing of the mutant
			}
			if problem != "" {
				return "skipped"
			}
			start = time.Now()
			v := patternRun(filepath.Join(root, pkg), out, nil, m, cpuRun(m, metered(m)))
			timed(&testMs, start)
			return v
		},
		split: func() (int64, int64) {
			mu.Lock()
			defer mu.Unlock()
			return buildMs, testMs
		},
		used: func(n int) (wallMs, cpuMs int64) {
			mu.Lock()
			defer mu.Unlock()
			sum := runs[n]
			delete(runs, n)
			return sum.wall.Milliseconds(), sum.cpu.Milliseconds()
		},
		progress: func(line map[string]any) { logProgress(root, line) },
		typeCheck: func(plan []mutant, pkg string) (map[int]bool, string) {
			return typeCheck(root, pkg, plan)
		},
		oneBuildOutput: func(plan []mutant, pkg string) (map[int]fallbackKind, string) {
			fell, out, k := oneBuildViewed(root, pkg, plan, func(overlay, out string) string {
				problem, _ := log().build("", pkg, overlay, out) // each problem gives every mutant a build of its own
				return problem
			}, timedVet(countedVet(func(overlay string) map[string][]vetFinding {
				return vetFindings(pkg, overlay)
			}, analyzers), &vetMs))
			views = k
			return fell, out
		},
		vetStats:    func() (int, int64) { return views, vetMs },
		vetFindings: func() map[string]int { return analyzers },
		caughtBy:    func() map[string]string { return names }, // asked once no run goes
		reads: func() map[string]*reads { // asked once no run goes
			maps.DeleteFunc(records, func(_ string, r *reads) bool { return r == nil })
			return records
		},
		tree: func(plan []mutant, pkg string) string {
			problem, line := childTree(log(), root, treeOf(root), treeOf(root)+".test", pkg, plan)
			line["event"], line["mutants"], line["problem"] = "tree", len(plan), problem
			logProgress(root, line)
			return problem
		},
		child: func(m mutant, pkg string) string {
			m.Runs = m.ChildRuns
			start := time.Now()
			v := switchedRun(filepath.Join(treeOf(root), pkg), treeOf(root)+".test", m, cpuRun(m, metered(m)))
			timed(&testMs, start)
			return v
		},
		switched: func(m mutant, pkg string) string {
			bin := filepath.Join(root, ".todd-passone", "bin", "onebuild")
			start := time.Now()
			v := switchedRun(filepath.Join(root, pkg), bin, m, cpuRun(m, metered(m)))
			timed(&testMs, start)
			return v
		},
	}
}

// runnerFor wires run's steps to the toolchain for cfg. In a run that only
// checks (#2130), each mutant that the type check leaves escapes.
func runnerFor(root string, cfg config) runner {
	if cfg.CheckOnly {
		return runner{
			typeCheck: func(plan []mutant, pkg string) (map[int]bool, string) { return typeCheckOwn(root, pkg, plan) },
			mutant:    func(mutant, entry, string) string { return "escaped" },
		}
	}
	rr := realRunner(root)
	rr.reruns = cfg.Reruns
	return rr
}

// todd embeds the helper and runs it in a shadow copy from the module root,
// the plan, listing and config under .todd-passone:
//
//	go run ./.todd-passone/main.go
func main() {
	root, _ := os.Getwd()
	cfg, plan, listing, problem := inputs()
	var rep report
	if problem == "" {
		rep, problem = run(plan, listing, cfg.Pkg, cfg.Workers, runnerFor(root, cfg))
	}
	if problem != "" {
		_, _ = os.Stderr.WriteString(problem + "\n")
		os.Exit(1)
	}
	f, _ := os.Create(".todd-passone/report.json")
	_ = json.NewEncoder(f).Encode(rep)
	_ = f.Close()
}
