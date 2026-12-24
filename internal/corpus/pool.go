package corpus

// PoolStep is one file change of a fixture, for a run that plays the
// fixtures' steps in any order (#1426).
type PoolStep struct {
	Name   string // its scenario and step
	Change Change // its More is a step of its own
}

// Pool is every change of a language's fixtures on base, in order: one for
// each change of a bash step's chain, none for a commit step.
func Pool(dir, language, base string) ([]PoolStep, error) {
	return nil, nil
}

// Applies says whether ch can be made in the tree at root: an old/new
// change while its old text is there once, a remove while its file is; an
// append or a write always.
func Applies(root string, ch Change) bool {
	return false
}
