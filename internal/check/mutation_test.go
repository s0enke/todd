package check

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The mutation tool first runs every test of the package once, unmutated:
// a test slower than the affected ones must not fail that run (#309).
func TestMutationBaselineOutlastsPerMutant(t *testing.T) {
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSlow(t *testing.T) {\n\ttime.Sleep(2 * time.Second)\n}\n",
	})
	l := golang.Go{}

	_, problem := mutantSet(l, LoadConfig(), l.ParseSurvivors, root, ".", nil, []string{"Add"})

	if problem != "" {
		t.Error(problem)
	}
}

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
