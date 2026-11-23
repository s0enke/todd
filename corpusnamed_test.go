package todd_test

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
)

// A scenario that names its languages claims each of them: each has a
// fixture or an opt-out (#787). TestCorpusIntegrity checks every scenario
// for the corpus languages; this covers each language a scenario names
// (php, toy too), so a PHP-only scenario can't sit with no PHP fixture.
// A language with no opt-out file has none.
func TestCorpusNamedLanguagesHaveFixtures(t *testing.T) {
	catalogue, ids := readCatalogue(t)
	for _, id := range ids {
		for _, language := range catalogue[id].Languages {
			optOut, err := corpus.OptOut(corpusDir, language)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Fatal(err)
			}
			_, opted := optOut[id]
			if _, err := os.Stat(corpus.FixturePath(corpusDir, language, id)); err != nil && !opted {
				t.Errorf("%s/%s: named in its languages, but no fixture and no opt-out", language, id)
			}
		}
	}
}
