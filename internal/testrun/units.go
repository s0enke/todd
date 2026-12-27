package testrun

import "github.com/s0enke/todd/internal/lang"

// UnitsQ asks for the results of units on a tree, of every unit if Units is
// nil; First then counts for nothing. First are the first-pass units:
// whole-package units that run after Units, one at a time in order, until
// one passes (#418); if the language can't, or the run stops at its first
// failure, they run with Units. They run also when each of Units has a
// stored result.
type UnitsQ struct {
	Root  string            // the project's root
	Files map[string]string // files set over the root's
	Units []lang.Unit
	First []lang.Unit
	// Dir is a ready shadow copy of the tree, which the caller removes; "" if
	// the adapter is to make one. It is a step on the way: #2047 moves the
	// copy behind the port and removes this field.
	Dir string
	// Timed says that the caller measures the run: a stored result has no time
	// of now, so each unit runs (Q136).
	Timed bool
}

// UnitsA is the answer to UnitsQ: the run's result, with its cause if amber,
// and whether each unit passed. A first-pass unit that the run did not reach
// has no result. A run that could not start is a Problem.
type UnitsA struct {
	Result  lang.Result
	Cause   string
	Results map[lang.UnitID]bool
	Problem string
}

// NamedQ asks for the results of the tests of Names on a tree, in whichever
// packages have them. A run of them builds every package. Root may be empty if
// Dir is set, as the dirty run asks: #2047 passes the root and removes Dir.
type NamedQ struct {
	Root  string            // the project's root
	Files map[string]string // files set over the root's
	Names []string
	Dir   string // as UnitsQ's
	// UnitsOf gives every unit that a run of a name runs, by name; with it a
	// name is also answered by the stored results of its units (#1077). It is
	// a function because it scans the tree (a median of 2.2 s on this repo):
	// that must not happen when no stored result of a unit may count, as no
	// run by name saw the tree build. Nil: names are taken by name only.
	UnitsOf func() map[string][]lang.UnitID
}

// NamedA is the answer to NamedQ: the run's result, with its cause if amber,
// and whether each unit passed. A run that timed out, or that is a Problem as
// it could not start, gives no output: its result says nothing of the tests.
type NamedA struct {
	Result   lang.Result
	Cause    string
	Units    map[lang.UnitID]bool
	Builds   bool // the run showed that every package of the tree builds (#1077)
	TimedOut bool
	Problem  string
}

// Results answers for the results of tests on a tree. It is not part of
// Maps: a result is taken by its key, a map as the nearest one kept (#1592).
type Results interface {
	Units(q UnitsQ) UnitsA
	Named(q NamedQ) NamedA
}
