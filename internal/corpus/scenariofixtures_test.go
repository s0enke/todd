package corpus

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
)

// ScenarioFixtures are a language's fixtures, with an error naming every
// one that has no catalogue scenario (#933); without a catalogue, all of
// them.
func TestScenarioFixtures(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
		err   func(error) bool
	}{
		{"orphans", map[string]string{
			"catalogue.yaml": "kept: {}\n", "toy/fixtures/kept.yaml": "", "toy/fixtures/stray.yaml": "", "toy/fixtures/zz.yaml": "",
		}, []string{"kept", "stray", "zz"}, func(err error) bool {
			return err != nil && err.Error() == "fixtures without a catalogue scenario: stray, zz"
		}},
		{"every fixture a scenario", map[string]string{
			"catalogue.yaml": "kept: {}\nother: {}\n", "toy/fixtures/kept.yaml": "",
		}, []string{"kept"}, func(err error) bool { return err == nil }},
		{"no catalogue", map[string]string{
			"toy/fixtures/kept.yaml": "",
		}, []string{"kept"}, func(err error) bool {
			return err != nil && err.Error() == "fixtures without a catalogue scenario: kept"
		}},
		{"no fixtures", map[string]string{
			"catalogue.yaml": "kept: {}\n",
		}, nil, func(err error) bool { return errors.Is(err, fs.ErrNotExist) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, tc.files)

			got, err := ScenarioFixtures(dir, "toy")

			if !slices.Equal(got, tc.want) || !tc.err(err) {
				t.Errorf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
