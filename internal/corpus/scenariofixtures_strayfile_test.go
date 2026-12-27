package corpus

import (
	"slices"
	"strings"
	"testing"
)

// A file in the catalogue folder that is no scenario's is the error of
// ScenarioFixtures, which names it: the scenarios sorted after it are not
// listed, so their fixtures are no orphans (#1527).
func TestScenarioFixturesNameAStrayCatalogueFile(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"catalogue/red/a.yaml": "{", "catalogue/red/b.md": "", "catalogue/red/c.yaml": "{",
		"toy/fixtures/red/a.yaml": "{", "toy/fixtures/red/c.yaml": "{",
	})

	got, err := ScenarioFixtures(dir, "toy")

	if want := []string{"red/a", "red/c"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if err == nil || !strings.Contains(err.Error(), "catalogue/red/b.md: want a scenario's file") {
		t.Errorf("got %v, want an error that names the stray file", err)
	}
}
