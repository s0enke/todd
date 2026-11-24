package lang

// Detected says whether a run with a mutant in place, of result r and
// cause, detected it (CONTEXT.md): it is not green, unless no test ran in
// it (#707), as when the tests chosen for it are gone after a cut.
func Detected(r Result, cause string) bool {
	return r != Green && cause != "zero-tests"
}
