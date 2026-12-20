package corpus

import (
	"strings"
	"testing"
)

// A commit step runs git commit -am in the scenario repo and gets no
// verdict (#1640): todd judges no edit there, so an expect, cause or after
// on it would be set and never read, and the reader rejects it.
func TestCatalogueCommitStep(t *testing.T) {
	for _, c := range []struct {
		name, step, err string
	}{
		{"bare", "{kind: commit, does: commit the tree}", ""},
		{"with expect", "{kind: commit, expect: allow}", "a: step 2: commit"},
		{"with cause", "{kind: commit, cause: refactor}", "a: step 2: commit"},
		{"with after", "{kind: commit, after: green}", "a: step 2: commit"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n" +
				"    - {kind: edit, expect: allow, cause: refactor, after: green}\n" +
				"    - " + c.step + "\n"})

			catalogue, _, err := Catalogue(dir)

			if c.err == "" {
				if err != nil {
					t.Fatalf("err %v, want none", err)
				}
				if got := catalogue["a"].Steps[1].Kind; got != "commit" {
					t.Errorf("kind %q, want commit", got)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("err %v, want one naming %q", err, c.err)
			}
		})
	}
}

// Of two commit steps with a verdict the reader names the first.
func TestCatalogueCommitStepFirstError(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n" +
		"    - {kind: commit, after: green}\n" +
		"b:\n  intent: two\n  steps:\n" +
		"    - {kind: commit, after: green}\n"})

	_, _, err := Catalogue(dir)

	if err == nil || !strings.HasPrefix(err.Error(), "a: step 1: commit") {
		t.Errorf("err %v, want one naming a: step 1", err)
	}
}
