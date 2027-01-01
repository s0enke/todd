package testrun

// View is a part of the tree: the files that Without does not name. The
// pointer is its identity: a caller makes one View for each set of files, so
// that the tree is not read anew for each question.
type View struct{ Without func(path string) bool }

// ReportQ asks for the report of each of Runs, mutation runs on one tree.
type ReportQ struct {
	Root  string            // the project's root
	Files map[string]string // files set over the root's
	View  *View             // the files that the reports depend on; nil: each file
	Runs  []MutationRun
	// Keep says whether the report of a run may answer a later question. Only
	// the caller can read a report.
	Keep func(report []byte) bool
}

// MutationRun is what tells a mutation run on a tree from each other one. Only
// the types of this package are mutation runs.
type MutationRun interface{ mutationRun() }

// ToolRun is a run of the mutation tool itself.
type ToolRun struct {
	Argv        []string
	Part, Parts int // the run has part Part of Parts of the mutants (#980); if Parts is 0, it has each one and Part only numbers it
}

func (ToolRun) mutationRun() {}

// HelperRun is a run of the pass-one helper in place of the tool (#1090).
type HelperRun struct {
	Argv        []string // the tool's
	Fingerprint string   // the helper's
	Planned     bool     // the coverage map chose the tests (#1094)
	// Kept and Only are what stored answers spare the run (#2135): a mutant of
	// Kept does not run, and one of Only runs against the tests named there.
	// The report of the whole run also answers for a run in part.
	Kept map[string]bool
	Only map[string][]string
}

func (HelperRun) mutationRun() {}

// CheckRun is a run of the helper that only type-checks the mutants that Argv
// lists (#2130).
type CheckRun struct {
	Argv        []string
	Fingerprint string // the helper's
}

func (CheckRun) mutationRun() {}

// CaughtRun is a run of the helper on chosen mutants of a package (#1096).
type CaughtRun struct {
	Fingerprint string // the helper's
	Package     string
	Tests       map[string][]string // by mutant id
}

func (CaughtRun) mutationRun() {}

// ReportA is the answer to ReportQ: one report for each of its runs, in their
// order.
type ReportA []Report

// Report is the report of a run. A run with no mutant left has none, and so
// has one that did not start, as another one failed.
type Report struct {
	Bytes   []byte
	Stored  bool   // from an earlier run
	Problem string // why the run failed or was cut; Bytes may hold what it gave before
}

// Reports answers for the reports of mutation runs.
type Reports interface {
	Report(q ReportQ) ReportA
}
