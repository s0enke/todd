package corpus

import (
	"strings"
	"testing"
)

// No check judges an outside step (#1425), so an expect, cause or after on
// it would be set and never read, and the reader rejects it.
func TestCatalogueOutsideStep(t *testing.T) {
	for _, c := range []struct {
		name, step, err string
	}{
		{"bare", "{kind: outside, does: a Bash write}", ""},
		{"with expect", "{kind: outside, expect: allow}", "a: step 1: outside"},
		{"with cause", "{kind: outside, cause: refactor}", "a: step 1: outside"},
		{"with after", "{kind: outside, after: green}", "a: step 1: outside"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n    - " + c.step + "\n"})

			_, _, err := Catalogue(dir)

			if c.err == "" {
				if err != nil {
					t.Errorf("err %v, want none", err)
				}
				return
			}
			if err == nil || !strings.HasPrefix(err.Error(), c.err) {
				t.Errorf("err %v, want one naming %q", err, c.err)
			}
		})
	}
}
