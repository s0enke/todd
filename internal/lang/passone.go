package lang

import "time"

// PassOneRun is what todd decides for a pass-one run of a package through the
// embedded helper (#1090, #1118): the mutants its Listing lists, with the
// production in Files (or read from Root for a file Files omits), which no
// adapter reads since core applies the diffs (#1137), and Checked set when todd's preamble already built the package, ran its tests and
// self-checked the wrapper. Each mutant runs against Tests (nil: all the
// package's tests), stopped after Limit, which core always sets: Q84's limit
// for the preamble's timed run, or a selection's (#1102, #497, #1135).
// Mutants, set with Listing left nil, are the run's mutants, each against its
// own tests at Limit (#1148): mutant i's verdict is entry i's. Mutated is each
// mutant's file with its diff applied, by mutant ID: core applies the diffs
// (#1137), the adapter writes them as overlays.
type PassOneRun struct {
	Listing []byte
	Root    string
	Files   map[string]string
	Checked bool
	Tests   []string
	Limit   time.Duration
	Mutants []PassOneMutant
	Mutated map[string]string
}

// PassOneMutant is a mutant of a pass-one run with the tests it runs against
// (#1148).
type PassOneMutant struct {
	Mutant Mutant
	Tests  []string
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
type PassOneStats struct {
	Reruns                  int
	OwnBuilds               int
	WholeFallback           bool
	TypeCheckRemoved        int
	TypeCheckRemovedMutants []PassOneRemoved
	TypeCheckMs             int64
	TypeCheckProblem        string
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
