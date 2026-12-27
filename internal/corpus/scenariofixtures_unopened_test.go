package corpus

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// ScenarioFixtures compares ids and opens no scenario's file and no fixture:
// the test that asks for the ids depends on none of their contents (#1527).
// Links to nowhere, which can't be opened, give no error. An lstat of one
// succeeds, so this does not show that no fixture's state is asked for.
func TestScenarioFixturesOpenNoScenario(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"catalogue/red/a.yaml": "{", "toy/fixtures/red/a.yaml": "{"})
	for _, name := range []string{"catalogue/red/b.yaml", "toy/fixtures/red/b.yaml"} {
		if err := os.Symlink("nowhere", filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}

	got, err := ScenarioFixtures(dir, "toy")

	if want := []string{"red/a", "red/b"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}
