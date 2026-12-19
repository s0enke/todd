package corpus

import (
	"strings"
	"testing"
)

// A deny step may name the checkpoint's cause where it differs from the
// edit path's: a cause that reads the last green, as test-weakened after a
// committed-content Write (#1579, #1575), is untested-change against HEAD.
// Anywhere else the field is an error, so it is never set and unread.
func TestCatalogueCheckpoint(t *testing.T) {
	for _, c := range []struct {
		name, step, want, err string
	}{
		{"another checkpoint cause", "expect: deny, cause: test-weakened, checkpoint: untested-change", "untested-change", ""},
		{"none", "expect: deny, cause: test-weakened", "", ""},
		{"on an allow", "expect: allow, cause: refactor, checkpoint: untested-change", "", "a: step 1: checkpoint"},
		{"the step's own cause", "expect: deny, cause: untested-change, checkpoint: untested-change", "", "a: step 1: checkpoint"},
		{"no checkpoint cause", "expect: deny, cause: test-weakened, checkpoint: test-passes", "", "a: step 1: checkpoint"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n" +
				"    - {kind: edit, after: green, " + c.step + "}\n"})

			catalogue, _, err := Catalogue(dir)

			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Errorf("err %v, want one naming %q", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("err %v, want checkpoint %q", err, c.want)
			}
			if got := catalogue["a"].Steps[0].Checkpoint; got != c.want {
				t.Errorf("checkpoint %q, want %q", got, c.want)
			}
		})
	}
}
