package testrun

// PassTwoQ asks for the tests that do not detect a mutant in pass two.
type PassTwoQ struct {
	Root         string            // the project's root
	Files        map[string]string // files set over the root's
	View         *View             // the files that the answer depends on
	File, Mutant string            // the mutant's file and id
}

// KeptAnswers is the port for the answers that the detection map (Q94) keeps
// between checks (#1596).
type KeptAnswers interface {
	// PassOne is the answer to q as it was kept: the caller says whether it
	// still holds.
	PassOne(q PassOneQ) PassOneA
	// KeepPassOne keeps answer as the answer to q, in place of the one before.
	KeepPassOne(q PassOneQ, answer []byte)
	// PassTwo are the ids of the tests that are known not to detect the mutant
	// of q; nil: none is known.
	PassTwo(q PassTwoQ) []string
	// KeepPassTwo keeps ids as the answer to q, in place of the one before.
	KeepPassTwo(q PassTwoQ, ids []string)
}
