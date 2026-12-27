package corpus

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
)

// Read gives one scenario from its own file, catalogue/<id>.yaml, and opens
// no other: a broken neighbour does not matter (#1527). The file holds the
// one entry its path names. Anything else is an error that names the file or
// the scenario; so is an entry the reader rejects, or one that is not there.
func TestReadScenario(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"catalogue/red/a.yaml":      "red/a:\n  intent: one\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: green}\n",
		"catalogue/red/typo.yaml":   "red/typo:\n  intnet: one\n",
		"catalogue/red/commit.yaml": "red/commit:\n  steps:\n    - {kind: commit, expect: allow}\n",
		"catalogue/red/other.yaml":  "red/a:\n  intent: one\n",
		"catalogue/red/two.yaml":    "red/two:\n  intent: one\nred/a:\n  intent: one\n",
	})

	sc, err := Read(dir, "red/a")

	want := Scenario{Intent: "one", Steps: []Step{{Kind: "edit", Expect: "allow", Cause: "red", After: "green"}}}
	if err != nil || !reflect.DeepEqual(sc, want) {
		t.Errorf("got %+v, %v; want %+v", sc, err, want)
	}
	for id, want := range map[string]string{
		"red/typo":   "intnet",
		"red/commit": "red/commit: step 1: commit",
		"red/other":  "want the one scenario red/other",
		"red/two":    "want the one scenario red/two",
	} {
		if _, err := Read(dir, id); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want an error with %q", id, err, want)
		}
	}
	if _, err := Read(dir, "red/gone"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("no such scenario: %v, want %v", err, fs.ErrNotExist)
	}
}
