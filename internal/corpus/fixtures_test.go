package corpus

import (
	"slices"
	"testing"
)

// Fixtures are the ids of a language's fixtures, also in subdirs, in
// order; other files are none. A language without fixtures is an error.
func TestFixtures(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"toy/fixtures/red/b.yaml": "",
		"toy/fixtures/a.yaml":     "",
		"toy/fixtures/README":     "",
		"toy/opt-out.yaml":        "",
	})

	got, err := Fixtures(dir, "toy")
	_, missing := Fixtures(dir, "go")

	if want := []string{"a", "red/b"}; !slices.Equal(got, want) || err != nil || missing == nil {
		t.Errorf("got %q, %v; go: %v; want %q, no error; go: an error", got, err, missing, want)
	}
}
