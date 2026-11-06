package check

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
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

// The mutation tool gets the functions in sorted order, whatever order they
// were collected in (#347): the same call has the same command, so its
// stored report can be found (#350). nil still means the whole package.
func TestMutationGetsFuncsSorted(t *testing.T) {
	for _, c := range []struct{ funcs, want []string }{
		{[]string{"Zed", "Alpha", "Mid"}, []string{"Alpha", "Mid", "Zed"}},
		{nil, nil},
	} {
		var got []string
		// No TODD_MUTATION_TIMEOUT: the call is made, the tool never runs.
		mutantSet(recording{golang.Go{}, &got}, Config{}, nil, t.TempDir(), ".", nil, c.funcs)
		if !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
			t.Errorf("%q: the mutation call got %q, want %q", c.funcs, got, c.want)
		}
	}
}
