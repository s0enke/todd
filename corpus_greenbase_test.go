package todd_test

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// recordGreenBase saves the last-green record of a scenario's base in dir
// when its tests are green, as a session has one after its first green
// check (#963). A red or amber base gets none.
func recordGreenBase(t *testing.T, l lang.Language, language, dir string, fx corpus.Fixture) {
	t.Helper()
	r, _, _, problem := runner.Tests(l, runner.LoadConfig(), dir, nil)
	if problem != "" {
		t.Fatal(problem)
	}
	if r != lang.Green {
		return
	}
	files, err := corpus.Files(corpusDir, language, fx)
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := base.Next(l, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(dir, rec); err != nil {
		t.Fatal(err)
	}
}
