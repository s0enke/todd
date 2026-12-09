package corpus

import "testing"

// A scenario can start outside a git repository (#560); without start, its
// base is committed as HEAD.
func TestCatalogueStart(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  start: no-repository\nb:\n  intent: two\n"})

	catalogue, _, err := Catalogue(dir)

	if err != nil || catalogue["a"].Start != "no-repository" || catalogue["b"].Start != "" {
		t.Errorf("catalogue %v, %v; want a without a repository, b committed", catalogue, err)
	}
}
