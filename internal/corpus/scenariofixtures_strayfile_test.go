package corpus

import (
	"slices"
	"testing"
)

// A file in the catalogue folder that is no scenario's is the error of
// ScenarioFixtures, the one IDs gives: the scenarios sorted after it are not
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
	_, want := IDs(dir)
	if err == nil || want == nil || err.Error() != want.Error() {
		t.Errorf("got %v, want the error of IDs: %v", err, want)
	}
}
