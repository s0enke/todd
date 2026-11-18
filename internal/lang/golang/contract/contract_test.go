// Package contract holds the Go adapter's contract rows (Q100): each
// catalogue step's tree through go test -json and Parse, compared with
// the step's after. They live outside golang so that golang's mutants meet
// only its fast unit tests first, and real go test runs only for the
// mutants those miss.
package contract

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/langtest"
)

// Each catalogue scenario that applies to Go, and Go doesn't opt out of,
// gives its rows; each row's tree gives Go the step's after. GOFLAGS is
// cleared: the coverage map sets -cover for the tests' own builds, never
// for the tools a row runs (#166).
func TestContract(t *testing.T) {
	rows, err := langtest.Rows("go", goScenarios(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			if err := r.Check(golang.Go{}, t.TempDir(), []string{"GOFLAGS="}); err != nil {
				t.Error(err)
			}
		})
	}
}

// goScenarios are the catalogue's scenarios that apply to Go, without its
// opt-outs.
func goScenarios(t *testing.T) []string {
	t.Helper()
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	catalogue, ids, err := corpus.Catalogue(dir)
	if err != nil {
		t.Fatal(err)
	}
	optOut, err := corpus.OptOut(dir, "go")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, id := range ids {
		if _, opted := optOut[id]; !opted && catalogue[id].AppliesTo("go") {
			out = append(out, id)
		}
	}
	return out
}
