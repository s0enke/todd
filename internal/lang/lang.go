// Package lang defines a language adapter: what todd needs to know about one
// programming language.
package lang

import "time"

// Kind is what a file is to todd.
type Kind int

const (
	Production Kind = iota + 1
	Test
	Other // neither (docs, config): not gated
)

// Result of a test run.
type Result int

const (
	Green Result = iota + 1
	Red          // a test failed on an assertion
	Amber        // tests broke without an assertion failure
)

func (r Result) String() string {
	switch r {
	case Green:
		return "green"
	case Red:
		return "red"
	case Amber:
		return "amber"
	}
	return ""
}

// Analysis is a helper command todd runs, e.g. the one that maps each test
// unit's coverage (Units). Files (relative path -> content) are written into
// the project root first, so it only runs in a shadow copy. Fresh, if set,
// is a path in the shadow copy that the runner removes before it writes
// Files, so nothing of the project is left there (#1481); only
// runner.Conversions and runner.Bindings read it. Stdin is what the command
// reads on stdin (Q148); runner.Bindings and the run of an InitOrderCommand
// do not pass it.
type Analysis struct {
	Fresh string
	Files map[string][]byte
	Argv  []string
	Stdin []byte
}

// CoverageMap is the code each test unit ran, and the files a copy of may
// run where coverage cannot see it (Q105): their lines are covered through
// the lines standing for them too.
type CoverageMap struct {
	Units  []Unit
	Unseen []string
	// Packages is every package the map has units of, or the last run
	// listed: package -> its dir, relative to the root (#821). Go's runs
	// list every package, one without tests too; PHP's only the classes
	// that ran.
	Packages map[string]string
	// Embedding are the packages whose code, tests' too, embeds files: a new
	// file under a package's folder may be in its embeds (#1528). Whether one
	// is, only the tool knows.
	Embedding []string  `json:",omitempty"`
	Times     *MapTimes `json:"-"` // of the run that gave the map, not kept with it; nil: the adapter does not measure them
}

// MapTimes is where a coverage map run's time went, by phase (#1511): the
// builds of the test binaries with the listing of their tests, the tests,
// their data sets.
type MapTimes struct {
	Build, Tests, Sets time.Duration
	Packages           []PackageBuild
}

// PackageBuild are the wall times of one package's test binary: its build,
// beside those of other packages, and the listing of its tests.
type PackageBuild struct {
	Package     string
	Build, List time.Duration
}

// Unit is one test that runs alone, and the code it ran.
type Unit struct {
	Package, Test string
	Ran           []Block
	Failed        bool          // failed while mapped: counts as running everything
	Elapsed       time.Duration // how long it ran while mapped (#396)
	CPU           time.Duration // its CPU time then, user + sys; zero: not measured (#1439)
	Read          *Reads        `json:",omitempty"` // the files it read; nil: the adapter can't tell (#1528)
	Broke         string        `json:",omitempty"` // why it failed if no check of the test did: panic, timeout or package-failed (#2096)
}

// Reads are the files of the project one unit read, relative to the root.
type Reads struct {
	All   bool     `json:",omitempty"` // it may have read every file
	Files []string `json:",omitempty"` // opened, there or not
	Dirs  []string `json:",omitempty"` // listed
	Stats []string `json:",omitempty"` // asked for by stat
	// Programs are the programs outside the project that it opened or started,
	// by path (#2068). What they read is in no record.
	Programs []string `json:",omitempty"`
}

// UnitID is a unit's identity: its package and test (#1230).
type UnitID [2]string

// Block is lines From..To of File (relative to the project root).
type Block struct {
	File     string
	From, To int
	Child    bool `json:",omitempty"` // a child process of the test ran it, if the adapter can tell (#1740); Go: also what a test process ran that ends by os.Exit in a test
}

// Shape is a source file in a form free of positions and formatting: a hash
// of its skeleton (all but functions and imports), of its imports, and its
// functions by key.
type Shape struct {
	Skeleton string
	Imports  string // whether a change loads new code is the adapter's question (Q66)
	Funcs    map[string]Func
	Classes  []string // the classes it declares, by full name (PHP, #286)
	Names    []string // the classes it names, by full name (PHP, #286)
}

// Func is a function's lines and a hash of its signature and body. Layout
// is the adapter's value of where its code sits: the line of each token
// relative to the function's first (comments are no tokens). The coverage
// map's blocks of the function hold only while it is equal (#1648). It is
// compared always: a map from before Layout (the value "" where the tree
// has one) is rebuilt whole, once.
type Func struct {
	Body     string
	Layout   string
	From, To int
	Implicit bool // may run with no call that names it: a method (through an interface), an init
}

// Mutant is one small change to production code, as the mutation tool
// reports it. Equal fields: the same mutant in two runs.
type Mutant struct {
	File    string
	Line    int
	Mutator string
	Diff    string
	ID      string // the tool's identity: lines added above keep it (#231)
}

// Parsed is what the parse methods of Language answer for one source.
type Parsed struct {
	Shape    Shape
	Tests    map[string]string
	NonTests string
	Stmts    map[int]int // as StatementLines
}

// Decl is one declaration of a test file's code but its tests (Q90), or of
// a production file (#720). Kind and Lines say what and where it is; two
// declarations compare by the rest, so a moved one is unchanged (#1441).
type Decl struct {
	Kind      string `json:",omitempty"` // const, var, type, func, import or directive; "" for the package clause and a free comment
	Lines     [2]int // the first and last line of Source in its file
	Source    string
	Removable bool   // gone, it cannot change other tests' outcome
	Addable   bool   // new, it cannot either, if an import links nothing new (Q95)
	Import    string // the path an import imports
	Receiver  string // a method's receiver type: addable only if new too (Q95)
	Type      string // the type a type declaration declares alone, not an alias
	Func      string // a function's key in Shape's Funcs; "" for init and a directed one: compared whole (#764)
	Names     string `json:",omitempty"` // the names a const, var or type declaration declares, with a space between two: its keys in Bindings (#2231)
}

// Parser is an adapter that parses through the exec prefix, in one run for
// many sources, not in todd's process (#305).
type Parser interface {
	// ParseCommand reads a JSON object (key -> source) on stdin.
	ParseCommand() []string
	// ParseSources reads its stdout: each key it could parse -> its parse.
	ParseSources(stdout []byte) (map[string]Parsed, error)
}

// DiffMutator is an adapter whose mutation tool can mutate only the lines
// `git diff HEAD` changes (#361, ADR 0010).
type DiffMutator interface {
	// DiffMutation is Mutation of the package in dir on those lines only.
	DiffMutation(dir string) (argv []string, report string)
	// TestsDiffMutation is DiffMutation with only tests run against each
	// mutant, each run stopped after limit (#496).
	TestsDiffMutation(dir string, tests []string, limit time.Duration) (argv []string, report string)
}

// DiffMutantLister is a DiffMutator that can also list the mutants of only
// the changed lines, for the pass-one helper to run exactly the diff run's set
// (#1102); todd lists through it inside runner.BaseRepo.
type DiffMutantLister interface {
	// DiffMutantList is MutantList of the changed lines only.
	DiffMutantList(dir string) (argv []string, report string)
}

// FuncsDiffMutantLister is a DiffMutantLister whose listing can also narrow to
// some functions, as FuncsDiffMutator narrows the run (#754, #1102): the
// pass-one helper lists only the mutants the diff run of funcs would run, so a
// funcs-narrowed run and its listing stay the same set. nil funcs is the whole
// diff.
type FuncsDiffMutantLister interface {
	// DiffMutantListOf is DiffMutantList of the changed lines in funcs only.
	DiffMutantListOf(dir string, funcs []string) (argv []string, report string)
}

// FuncsDiffMutator is a DiffMutator whose diff mode can also narrow to some
// functions (#754): a shard of the functions holding a package's changed
// lines. nil funcs is the diff mode of the whole package.
type FuncsDiffMutator interface {
	// DiffMutationOf is DiffMutation of the changed lines in funcs only.
	DiffMutationOf(dir string, funcs []string) (argv []string, report string)
	// TestsDiffMutationOf is TestsDiffMutation of the changed lines in
	// funcs only.
	TestsDiffMutationOf(dir string, funcs, tests []string, limit time.Duration) (argv []string, report string)
}

// TestsMutator is an adapter whose mutation tool can run only some tests
// against each mutant, with a per-mutant limit todd sets (#497).
type TestsMutator interface {
	// TestsMutation is Mutation with only tests run against each mutant,
	// each run stopped after limit.
	TestsMutation(dir string, funcs, tests []string, limit time.Duration) (argv []string, report string)
}

// Unconfirmer is an adapter whose mutation report lists the mutants whose
// run told nothing, a timeout or a tool error, for a rerun alone (#754).
type Unconfirmer interface {
	// ParseUnconfirmed reads the report: those mutants.
	ParseUnconfirmed(report []byte) ([]Mutant, error)
}

// CatchNamer is an adapter whose mutation report names the test that caught
// a mutant (#2133), so an edit of another test keeps the stored answer.
type CatchNamer interface {
	// CaughtBy is the top-level test that caught each mutant of the report,
	// by mutant ID: one that failed on it, the adapter says which. A caught
	// mutant whose test the report does not name is absent, never guessed:
	// after a panic or a limit, say.
	CaughtBy(report []byte) map[string]string
}

// MutantReader is an adapter whose mutation report says what the runs of each
// mutant read (#2068), so that todd knows when a mutant made a test read
// something that the tests do not read without it.
type MutantReader interface {
	// MutantReads are the reads of each mutant of the report, by mutant ID. A
	// mutant without a record is absent, which is not a record of nothing:
	// after a panic or a limit, say.
	MutantReads(report []byte) map[string]*Reads
}

// Resolver is an Unconfirmer that reruns each unconfirmed mutant alone and
// writes the reruns' verdicts into the report (#754).
type Resolver interface {
	Unconfirmer
	Planner
	// Rerun is the mutation run argv of only the mutant id, at the limit
	// of a run alone (Q77).
	Rerun(argv []string, id string) []string
	// Resolve is report with each unconfirmed mutant judged by its rerun's
	// report in reruns, by id: detected if a test failed or it timed out
	// again, survived if the tests passed.
	Resolve(report []byte, reruns map[string][]byte) ([]byte, error)
}

// Partitioner is an adapter whose mutation run of a whole package splits
// into parts by its listing (MutantList), so they run at once (#980): each
// part's run skips the other parts' mutants. A mutant the listing misses
// runs in every part, never in none.
type Partitioner interface {
	// Parts reads the listing into n parts, the same for the same listing:
	// the files (path -> content) that keep a run to each part.
	Parts(listing []byte, n int) ([]map[string]string, error)
	// Part is a whole package's mutation run argv that reads those files.
	Part(argv []string) []string
}

// MutationRun is what a mutation run needs beyond its argv (#400): whether
// it reruns one mutant alone, and the limit once its tests are checked. An
// adapter's Planned turns the base argv into the planned one.
type MutationRun struct {
	Mutant string        // "": every mutant; else only this one, alone (Q77)
	Limit  time.Duration // the tests are checked, by a preamble (#1136) or the test run port's answer (#1790): each mutant's limit core computed (Q84); 0: none given
}

// Planner is an adapter that plans a mutation run's argv in one place
// (#400): Planned turns a base mutation run argv into the run MutationRun
// describes — a rerun alone (Rerun) and, with the tests checked, with the
// limit core gives in Limit — so mutation composes neither across the package
// boundary.
type Planner interface {
	Planned(argv []string, run MutationRun) []string
}

// Preparer is an adapter whose mutation runs of a package share a preamble
// that runs once before them (#974): the timing of the unmutated tests and
// the self-check, which every shard and rerun would run again.
type Preparer interface {
	Planner
	// Preamble is the argv of the preamble of the mutation run argv. It
	// answers in the file file (relative to the root); "": it answers on
	// stdout (#1809).
	Preamble(argv []string) (preamble []string, file string)
	// Times reads that answer (#1136): timed is the unmutated tests' timed
	// run, which core turns into the prepared runs' limit by Q84's rule, and
	// own the preamble's own time. Planned, given that limit, turns a mutation
	// run argv, or a rerun's (Rerun), into one that runs after the preamble.
	Times(answer []byte) (timed, own time.Duration, err error)
}

// CrossTester is an adapter whose mutation run of a package can run tests
// of other packages (#477): PHP's runs Codeception's suites. Without it, a
// mutation run runs only the package's own tests (Go).
type CrossTester interface {
	// MutationRuns: a mutation run of the package in dir runs the tests of
	// the package at path, as a coverage map's Packages names it.
	MutationRuns(dir, path string) bool
}

// Vendored is an adapter whose dependencies live in a folder the exec prefix
// mounts, not in the shadow copy (#287).
type Vendored interface {
	// Vendor is that folder and the lock file that pins it, relative to the
	// project root.
	Vendor() (dir, lock string)
}

// BuildDeps is an adapter whose package list also says what each package's
// own build links, apart from what its tests import (#716).
type BuildDeps interface {
	// ParseBuildDeps reads DepsCommand's stdout: each package of the
	// project -> the packages its build links, itself included.
	ParseBuildDeps(stdout []byte) (map[string][]string, error)
}

// TestDepser is an adapter whose package list says what a package's tests
// link (#985): an import of one of those by a new test file runs no init
// the old tests didn't.
type TestDepser interface {
	// TestDeps reads DepsCommand's stdout: the packages the tests of the
	// package in dir (relative to the project root) link, itself included;
	// none for a dir without one.
	TestDeps(stdout []byte, dir string) (map[string]bool, error)
}

// TestDepDirser is an adapter whose package list says where the project's
// packages a package's tests link live (#1389): the reach a detection map
// answer is keyed on.
type TestDepDirser interface {
	// TestDepDirs reads DepsCommand's stdout: the dirs, relative to the
	// project root, of the project's packages the tests of the package in
	// dir link, its own included; empty for a dir without one. An adapter
	// whose coverage map lists embedded files (CoverageMap.Unseen) adds, for
	// each code file one of those packages or the tests embed, the dir of
	// the package that compiles it and of all that one links, and so on for
	// what these embed: a test may run a copy of it (#1913). nil: unknown,
	// as no listed package compiles such a file, the list lacks one of
	// those packages or has an error for it, or a build of one may take in
	// files the list does not tell (#1391).
	TestDepDirs(stdout []byte, dir string) (map[string]bool, error)
}

// BuiltFileser is an adapter whose package list says which of the
// project's files a build of its listed packages compiles (#1389): of the
// production files, only those can leave a detection map answer's key.
type BuiltFileser interface {
	// BuiltFiles reads DepsCommand's stdout: the files, relative to the
	// project root, that its listed packages in the project compile.
	BuiltFiles(stdout []byte) (map[string]bool, error)
}

// BuiltTestFileser is an adapter whose package list says which of the
// project's test files a test build of its listed packages compiles
// (#1410): a test file outside it, as one a build constraint excludes,
// runs no test.
type BuiltTestFileser interface {
	// BuiltTestFiles reads DepsCommand's stdout: the test files, relative
	// to the project root, that its listed packages' tests compile.
	BuiltTestFiles(stdout []byte) (map[string]bool, error)
}

// Function is a function of the project: its file, relative to the project
// root, and its name as the key of Shape.Funcs (#2069).
type Function struct{ File, Name string }

// TestCaller is an adapter that says which functions each test could call
// (#2069), so that a detection map answer outlives a change of a function
// that its tests could not call. It is an answer about one tree.
type TestCaller interface {
	// TestCallsCommand is the command that tells it for the packages in dirs,
	// relative to the project root.
	TestCallsCommand(dirs []string) []string
	// ParseTestCalls reads its stdout: by dir and test, each function of the
	// project that a run of the test could call, the code outside functions
	// that it runs included. A function that is named and not called counts
	// too. A larger set is safe. A dir is absent if its
	// answer is unknown, and present without a test if it has none.
	ParseTestCalls(dirs []string, stdout []byte) (map[string]map[string]map[Function]bool, error)
	// ListsTest says whether name is of a kind of test that ParseTestCalls
	// lists in full: such a test of a known dir that it lacks is not in the
	// tree. One of another kind that it lacks is unknown.
	ListsTest(name string) bool
}

// TestFilePackager is an adapter that names the package of a test file with
// no test run and no coverage map, also of a file no build compiles (#1917).
type TestFilePackager interface {
	// TestFilePackagesCommand is the command that tells the packages of
	// files, relative to the project root; nil if it takes none.
	TestFilePackagesCommand(files []string) []string
	// ParseTestFilePackages reads its stdout, nil without a command: each of
	// files -> its package, as a unit names it; one whose package is not
	// known is absent. It takes no path in stdout as one of the dir at hand
	// (DepsCommand).
	ParseTestFilePackages(files []string, stdout []byte) (map[string]string, error)
}

// TestPackager is an adapter whose package list says which packages only
// tests build against: their code is test code (#629).
type TestPackager interface {
	// ParseTestPackages reads DepsCommand's stdout: those packages' dirs,
	// relative to the project root.
	ParseTestPackages(stdout []byte) ([]string, error)
	// WithTestPackages is the adapter with the code files in these dirs as
	// test code.
	WithTestPackages(dirs []string) Language
	// TestPackages are the dirs WithTestPackages set (#1684): the test
	// packages a check decided for the tree it judges.
	TestPackages() []string
}

// Reclassified is an adapter that can say whether a file's kind is not its
// raw one because #629 reclassified it (a test package's code). An adapter
// that does not implement it has reclassified nothing, so raw == classified.
type Reclassified interface {
	// Reclassified reports whether file's kind differs from the adapter's
	// own (raw) kind for it (#1053): a test package's code, used by tests in
	// importing packages that a one-dir search does not reach (#1070).
	Reclassified(file string) bool
}

// TestFileEdit is what an edit to a test file changes next to its tests
// (#298).
type TestFileEdit struct {
	Helpers  map[int]bool        // lines, in the old file, of the functions it changes or removes
	Decls    []string            // the types and consts it changes or removes, sorted
	Added    []string            // the helpers, types and consts it adds that a test could name, sorted; Go leaves it empty when the add also runs on its own (a var, an Example, a Fuzz, an alias), and an add an adapter reports in Decls or Other blocks the shortcut too (#1052)
	Methoded map[string][]string // each old type the edit only gives a method, mapped to the method names it adds; the type is a Decl, which the flip fold at check time demotes to an unused addition when none of those methods makes it satisfy a new interface (#1054)
	Other    bool                // more than those and adding what no old test can use
	Runs     bool                // with Other false: it adds a part that runs without a test that names it, which leaves Added empty, or an import to a file that was there, which leaves Added as it is; a reader checks both, as an add can be Other instead (an init, a var with a call) (#1957)
}

// Additive is an adapter that tells what a test edit changes next to the
// tests (#298).
type Additive interface {
	// TestFileEdit: what the edit from the test file old to new changes
	// next to its tests.
	TestFileEdit(old, new []byte) (TestFileEdit, error)
	// Mentions: the tests of the test files files (path -> source) that
	// name one of names, and the lines (file -> lines) of the helpers that
	// do; whole: something that runs before every test names one.
	Mentions(files map[string][]byte, names []string) (tests []string, helpers map[string]map[int]bool, whole bool, err error)
}

// Deleter is an adapter that tells whether an edit only deletes, by the
// language's tokens (#1000). Without it, no edit is a removal.
type Deleter interface {
	// Deleted: whether new is old with lines deleted, and the lines of
	// old it deleted.
	Deleted(old, new []byte) (lines map[int]bool, ok bool)
}

// Keeper is an adapter that tells where the lines an edit that only
// deletes kept went (#1026), matched as its Deleter matches them.
type Keeper interface {
	// Kept: whether new is old with lines deleted, and each line of old
	// it kept with its line in new.
	Kept(old, new []byte) (lines map[int]int, ok bool)
}

// PackageTimer is an adapter that reads how long each package of a units
// run took (#515, Q83).
type PackageTimer interface {
	// PackageTimes reads the test command's stdout: each package's time
	// and result, by package; one without a result is absent.
	PackageTimes(stdout []byte) map[string]PackageTime
}

// FailureOutput is an adapter that reads what each failed unit printed, so
// a deny leaves it behind (#802).
type FailureOutput interface {
	// FailedOutput reads the test command's stdout: each failed unit's
	// output, by package and test like UnitResults.
	FailedOutput(stdout []byte) []Failure
}

// Failure is what a failed unit printed in a run (#802).
type Failure struct {
	Package, Test string
	Lines         []string // its output, in order
}

// PackageTime is how long a package's tests ran and whether they passed.
type PackageTime struct {
	Elapsed time.Duration
	Passed  bool
}

// FailFast is an adapter whose units run can stop at the first failing test
// (Q80): for runs that only ask whether any test fails.
type FailFast interface {
	// FirstFailureCommand is UnitsCommand that stops at the first failing
	// test; the units it did not run have no result.
	FirstFailureCommand(limit func([]Unit) time.Duration, units []Unit) []string
}

// FirstPass is an adapter whose units run can stop at the first passing
// package (#418): for a rerun that only asks whether a package passed
// before.
type FirstPass interface {
	// FirstPassCommand is UnitsCommand for units, then for each
	// whole-package unit of first alone, in order, until one passes; the
	// packages after it have no result.
	FirstPassCommand(limit func([]Unit) time.Duration, units, first []Unit) []string
}

// Unbuilt is an adapter whose toolchain leaves some code files out of every
// build (Go: under testdata): data a test may read, comments included, so
// an edit to one is never code-unchanged (Q85).
type Unbuilt interface {
	Unbuilt(path string) bool
}

// Language is a language adapter.
type Language interface {
	// Classify says what the file at path is.
	Classify(path string) Kind
	// Manifest is the file that marks a project root (e.g. go.mod).
	Manifest() string
	// TestCommand runs all tests of a project, as argv, within limit (Q84).
	TestCommand(limit time.Duration) []string
	// Parse reads the test command's stdout. cause says why a result is amber,
	// as a code from the fixed list (e.g. "compile-error"; deny reasons show it
	// as "amber/compile-error"). A red has a cause when no unit carries its
	// failure: "package-failed", a Go package failing outside its tests
	// (#1214).
	Parse(stdout []byte) (r Result, cause string)
	// Tests maps the tests a test file with this content declares to their
	// source in a fixed form, so two versions of a test compare equal if
	// only its formatting or comments changed.
	Tests(src []byte) (map[string]string, error)
	// NonTests prints everything in a test file but its tests (helpers,
	// setup), so two versions compare equal if only tests changed.
	NonTests(src []byte) (string, error)
	// Coverage runs the named tests of the package in dir (relative to the
	// project root) with coverage. It writes its profile to the file
	// profile (relative to the root).
	Coverage(dir string, tests []string) (argv []string, profile string)
	// Covered reads the profile: the functions of the package in dir (under
	// root) that the tests ran.
	Covered(root, dir string, profile []byte) ([]string, error)
	// ChangedFuncs names the functions of src that hold a changed line, or
	// nil for the whole package (new file, change outside any function).
	ChangedFuncs(src []byte, changed map[int]bool) ([]string, error)
	// StatementLines maps each line of a statement to the line the
	// statement starts on, where coverage counts it (#260); lines outside
	// statements are absent.
	StatementLines(src []byte) (map[int]int, error)
	// Mutation runs mutation testing on the production files of the package
	// in dir (relative to the project root); only the functions funcs unless
	// funcs is nil. The tool times each mutant itself. It answers in the
	// file report (relative to the root); "": it answers on stdout (#1809).
	Mutation(dir string, funcs []string) (argv []string, report string)
	// MutantList lists the mutants Mutation would run, without running
	// tests; ParseMutation reads its report (#223).
	MutantList(dir string, funcs []string) (argv []string, report string)
	// ParseMutation reads the report: the mutants the tests detected.
	ParseMutation(report []byte) ([]Mutant, error)
	// ParseSurvivors reads the report: the mutants no test detected,
	// including those on code no test ran.
	ParseSurvivors(report []byte) ([]Mutant, error)
	// Units runs each test unit of the project alone with coverage, tests
	// in other packages and binaries the tests run included (#118); only
	// these units unless only is nil (#145). If only is empty, no test runs,
	// but the packages still build, and ParseUnits wraps ErrNoBuild if they
	// do not (#2065); an adapter whose packages do not is an UnseenBuilder,
	// as Go is (#2059). PHP builds nothing then yet (#2098). The
	// command exits 0 also if a test fails: else the run did not take place.
	Units(limit time.Duration, only []Unit) *Analysis
	// Shape is a production file's source without positions and formatting.
	Shape(src []byte) (Shape, error)
	// ParseUnits reads its stdout: each unit and the code it ran, and the
	// files a copy of may run unseen.
	ParseUnits(stdout []byte) (CoverageMap, error)
	// UnitResults reads the test command's stdout: whether each unit (by
	// package and test) passed; one without a result (the run stopped
	// first) is absent (#229). A package whose tests do not build is
	// (package, "") false (#221).
	UnitResults(stdout []byte) map[UnitID]bool
	// UnitsCommand runs only these units, like TestCommand; a unit with Test
	// "" runs its whole package. It asks limit once per go test call (or the
	// language's own split), with that call's units: todd owns the rule, the
	// adapter the split (Q84).
	UnitsCommand(limit func([]Unit) time.Duration, units []Unit) []string
	// NamedTestsCommand builds every package, like TestCommand, but runs
	// only the tests with these names, in any package (none if empty).
	NamedTestsCommand(limit time.Duration, tests []string) []string
	// DepsCommand lists the project's packages and their dependencies. A
	// check may read the listing of another copy of the same tree (#1834),
	// so what reads the output takes no path in it as one of the dir at
	// hand: only relative to the project's root in the same output.
	DepsCommand() []string
	// ParseDeps reads its stdout: each package of the project -> the
	// packages its tests build with, itself included. A language without a
	// package graph gives ErrNoPackageGraph (#2229).
	ParseDeps(stdout []byte) (map[string][]string, error)
	// PackagesOf reads DepsCommand's stdout: each of files, relative to the
	// project root, that the project's tests can run -> its package, as a
	// unit names it, "" if the language cannot tell the name. A file they
	// cannot run is absent (#2201).
	PackagesOf(stdout []byte, files []string) (map[string]string, error)
}
