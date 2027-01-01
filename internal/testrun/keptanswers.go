package testrun

import "github.com/s0enke/todd/internal/savedby"

// PassOneQ asks for the answer of a function in pass one.
type PassOneQ struct {
	Root              string            // the project's root
	Files             map[string]string // files set over the root's
	View              *View             // the files that the answer depends on
	Package, Function string            // the function and its package dir
	IDs               string            // the ids of the package's tests, where the answer does not hold them
	Run               []string          // the mutation run of the function alone
	Code              []string          // the code that the key holds beside the tree
}

// Name is what the key of q says of the function and its run: the metrics name
// the answer by it.
func (q PassOneQ) Name() []string {
	return append([]string{"detection map, pass one", q.Package, q.Function, q.IDs}, q.Run...)
}

// PassOneA is a kept answer as its caller wrote it, and whose it is; no Bytes:
// none is kept.
type PassOneA struct {
	Bytes []byte
	Whose savedby.Clone
}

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
