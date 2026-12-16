package mutation

import (
	"github.com/s0enke/todd/internal/lang"
)

// recording is a language that records the functions its mutation call
// gets.
type recording struct {
	lang.Language
	funcs *[]string
}

func (r recording) Mutation(dir string, funcs []string) ([]string, string) {
	*r.funcs = funcs
	return r.Language.Mutation(dir, funcs)
}

// listingFiles is a mutation run whose report is the names at the top of
// the shadow copy.
type listingFiles struct{ lang.Language }

func (listingFiles) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "ls > report"}, "report"
}

// sleeping is a mutation run that takes 5 s.
type sleeping struct{ lang.Language }

func (sleeping) Mutation(string, []string) ([]string, string) {
	return []string{"sleep", "5"}, "report"
}
