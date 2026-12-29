package corpus

import (
	"strings"
	"testing"
)

// No check judges a commit or an outside step, so todd makes no start for it:
// the reader rejects a start on one, whether yes or no (#1700).
func TestCatalogueStartOnAnUnjudgedStep(t *testing.T) {
	for _, step := range []string{
		"{kind: commit, start: yes}",
		"{kind: commit, start: no}",
		"{kind: outside, start: yes}",
		"{kind: outside, start: no}",
	} {
		t.Run(step, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n    - " + step + "\n"})

			_, _, err := Catalogue(dir)

			if err == nil || !strings.HasPrefix(err.Error(), "a: step 1: ") {
				t.Errorf("err %v, want one naming step 1", err)
			}
		})
	}
}
