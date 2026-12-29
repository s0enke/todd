package lang

import "time"

// PassOneRun is what todd decides for a pass-one run of a package through the
// embedded helper (#1090, #1118): the mutants its Listing lists. Core builds
// one only when the tests this run names ran unmutated and passed: in
// the coverage run, as the test run port's answer says (#1790) or the units of
// the map that a caller gives mutation.Caught (#2058), or in
// its timing run of the mutants' units (#1205). The helper does not
// run these tests unmutated (#1904); only the child tests in the copy of the
// tree still run once so (#1740). Each mutant runs against Tests (nil: all the
// package's tests), stopped after Limit, which core always sets: Q84's limit for the
// answer's times, or a selection's (#1102, #497, #1135).
// Mutants, set with Listing left nil, are the run's mutants, each against its
// own tests at Limit (#1148): mutant i's verdict is entry i's. Mutated is each
// mutant's file with its diff applied, by mutant ID: core applies the diffs
// (#1137), the adapter writes them as overlays.
//
// CPULimit is the CPU time a mutant's run may burn, from its tests' CPU
// times in the coverage map (#1439). Core gives one for each run (#1791):
// the helper measures none.
//
// CheckOnly: no test of the package can detect a mutant (#2130), so the helper
// builds and runs none. The mutants that do not compile are its removed ones,
// all others survive. If it cannot tell which do not compile, the
// TypeCheckProblem of its stats says why.
type PassOneRun struct {
	Listing  []byte
	Tests    []string
	Limit    time.Duration
	CPULimit time.Duration
	Mutants  []PassOneMutant
	Mutated  map[string]string
	Reruns   string // "": the helper reruns a wall timeout alone itself; "defer": todd does, after every package; "alone": this run is that rerun (#1427)

	CheckOnly bool
}

// PassOneMutant is a mutant of a pass-one run with the tests it runs against
// (#1148) and the limit its run stops at (#1094); zero: the run's Limit.
// CPULimit is its CPU limit from those tests' CPU times (#1439); zero: the
// run's CPULimit. ByChild are those of Tests that reach the mutant through a
// child process (#1740): the mutant must be in what the child runs too.
type PassOneMutant struct {
	Mutant   Mutant
	Tests    []string
	ByChild  []string
	Limit    time.Duration
	CPULimit time.Duration
}

// PassOneStats are the per-package counts todd logs from a pass-one helper
// report (#1092, #1118, #1119): Reruns is how many mutants the helper reran
// alone after the queue, OwnBuilds how many of the one build's mutants fell back
// to their own overlay build because the planner could not switch them,
// WholeFallback whether the one build failed so every mutant fell back, and
// TypeCheckRemoved how many mutants the type check took out of the switch as
// detected without a build. TypeCheckRemovedMutants names each of those, so todd
// logs it by file, line, mutator and id, and TypeCheckMs is the type check's
// wall time. TypeCheckProblem is set when the type check could not run, so todd
// logs the error rather than the check removing none in silence. mutago's own
// report omits the fields, so the wrapper path reads them as zero.
// WholeFallbackOutput is the head of the failed one build's output, the
// compiler's lines verbatim (#1266). VetViews is how many vet views of a one
// build that compiled the helper vetted, and VetMs the wall time of all its
// vet runs: the views' and, when the one build failed, the failed build's
// (#1276, #1272). VetFindings counts those runs' findings by analyzer.
// CPULimited is how many mutants their CPU limit ended, detected with no
// rerun (#1047).
type PassOneStats struct {
	CPULimited              int
	VetViews                int
	VetMs                   int64
	VetFindings             map[string]int
	Reruns                  int
	OwnBuilds               int
	WholeFallback           bool
	WholeFallbackOutput     []string
	TypeCheckRemoved        int
	TypeCheckRemovedMutants []PassOneRemoved
	TypeCheckMs             int64
	TypeCheckProblem        string
	OwnBuildMutants         []PassOneOwnBuild
	TimedOut                []Mutant // a deferring run's wall timeouts, for todd's rerun alone (#1427)
}

// PassOneOwnBuild names a mutant that fell back to a build of its own
// (#1165), so todd logs it by file, line, mutator and id with the kind of
// fallback the helper recorded.
type PassOneOwnBuild struct {
	File    string
	Line    int
	Mutator string
	ID      string
	Kind    string
}

// PassOneRemoved names a mutant the type check took out of the switch (#1119),
// so todd logs it by the file and line it mutated, its mutator and its id.
type PassOneRemoved struct {
	File    string
	Line    int
	Mutator string
	ID      string
}

// PassOner is a language whose pass one todd can run through its embedded
// helper (#1090): PassOneFor returns the helper as a mutator for the run,
// PassOneStats reports the helper's per-package counts todd logs (#1092,
// #1118), and PassOneFingerprint fingerprints the embedded helper source so a
// report an older helper wrote is not reused (#1099).
type PassOner interface {
	PassOneFor(run PassOneRun) Language
	PassOneStats(report []byte) PassOneStats
	PassOneFingerprint() string
}
