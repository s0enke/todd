// Package contract holds the Go adapter's contract rows (Q100): each
// catalogue step's tree through go test -json and Parse, compared with
// the step's after. They live outside golang so that golang's mutants meet
// only its fast unit tests first, and real go test runs only for the
// mutants those miss.
package contract

import (
	"path"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/langtest"
)

// Each scenario with a Go fixture gives its rows; each row's tree gives Go
// the step's after. The scenario's own subtest reads it, so its rows depend
// on no other scenario's file (#2099). GOFLAGS is cleared: the coverage map
// sets -cover for the tests' own builds, never for the tools a row runs
// (#166).
func TestContract(t *testing.T) {
	for _, id := range goScenarios(t) {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			rows, err := langtest.Rows("go", []string{id})
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range rows {
				t.Run(path.Base(r.Name), func(t *testing.T) {
					t.Parallel()
					if err := r.Check(golang.Go{}, t.TempDir(), []string{"GOFLAGS="}); err != nil {
						t.Error(err)
					}
				})
			}
		})
	}
}

// goScenarios are the scenarios with a Go fixture, from the listing of the
// folders: it opens no scenario (#2099). TestCorpusIntegrity checks that
// they are the ones that apply to Go, without its opt-outs.
func goScenarios(t *testing.T) []string {
	t.Helper()
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	ids, err := corpus.ScenarioFixtures(dir, "go")
	if err != nil {
		t.Fatal(err)
	}
	return ids
}
