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

// Results answers for the results of tests on a tree. It is not part of
// Maps: a result is taken by its key, a map as the nearest one kept (#1592).
type Results interface {
	Units(q UnitsQ) UnitsA
}
