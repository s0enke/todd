package corpus

import (
	"strings"
	"testing"
)

// The edit check allows a change of a test that failed already at the start,
// and the checkpoint, which judges against HEAD and knows no start, denies
// the tree with test-passes (#1700). Such an allowed step names that cause,
// and the checkpoint replays it. On any other allowed step the field is an
// error, and a step without it is not replayed.
func TestCatalogueCheckpointOnAnAllowedStep(t *testing.T) {
	for _, c := range []struct {
		name, step string
		replayed   bool
		err        string
	}{
		{"after green", "expect: allow, cause: refactor, after: green, checkpoint: test-passes", true, ""},
		{"no field", "expect: allow, cause: refactor, after: green", false, ""},
		{"after red", "expect: allow, cause: red, after: red, checkpoint: test-passes", false, "a: step 1: checkpoint"},
		{"pending", "expect: allow, cause: refactor, after: green, pending: \"#1\", checkpoint: test-passes", false, "a: step 1: checkpoint"},
		{"another cause", "expect: allow, cause: refactor, after: green, checkpoint: untested-change", false, "a: step 1: checkpoint"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n" +
				"    - {kind: edit, " + c.step + "}\n"})

			catalogue, _, err := Catalogue(dir)

			if c.err == "" && err != nil {
				t.Errorf("err %v, want none", err)
			}
			if c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
				t.Errorf("err %v, want one naming %q", err, c.err)
			}
			if got := catalogue["a"].Steps[0].Replayed(); got != c.replayed {
				t.Errorf("Replayed() = %v, want %v", got, c.replayed)
			}
		})
	}
}
