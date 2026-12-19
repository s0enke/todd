package corpus

import (
	"strings"
	"testing"
)

// The checkpoint replays a deny step only where its cause is a checkpoint
// cause, it waits for no ticket, and the tree is green after it unless the
// cause is over-implemented (TestCheckpointCorpus). On any other step a
// checkpoint field would be set and never read, so the reader rejects it
// (roborev 1897, #1575).
func TestCatalogueCheckpointOnlyWhereReplayed(t *testing.T) {
	for _, c := range []struct {
		name, step, err string
	}{
		{"pending", "after: green, expect: deny, cause: test-weakened, pending: \"#1\", checkpoint: untested-change", "a: step 1: checkpoint"},
		{"a cause no checkpoint gives", "after: green, expect: deny, cause: test-passes, checkpoint: untested-change", "a: step 1: checkpoint"},
		{"after red", "after: red, expect: deny, cause: untested-change, checkpoint: test-weakened", "a: step 1: checkpoint"},
		{"over-implemented after red", "after: red, expect: deny, cause: over-implemented, checkpoint: untested-change", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n" +
				"    - {kind: edit, " + c.step + "}\n"})

			_, _, err := Catalogue(dir)

			if c.err == "" {
				if err != nil {
					t.Errorf("err %v, want none", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("err %v, want one naming %q", err, c.err)
			}
		})
	}
}

// Of two misplaced checkpoint fields the reader names the first.
func TestCatalogueCheckpointFirstError(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  steps:\n" +
		"    - {kind: edit, after: green, expect: allow, cause: refactor, checkpoint: untested-change}\n" +
		"b:\n  intent: two\n  steps:\n" +
		"    - {kind: edit, after: green, expect: allow, cause: refactor, checkpoint: untested-change}\n"})

	_, _, err := Catalogue(dir)

	if err == nil || !strings.HasPrefix(err.Error(), "a: step 1: checkpoint") {
		t.Errorf("err %v, want one naming a: step 1", err)
	}
}

// Replayed is the one home of the checkpoint's filter: TestCheckpointCorpus
// replays a step where it says yes, and the reader takes a checkpoint
// field nowhere else.
func TestStepReplayed(t *testing.T) {
	for _, c := range []struct {
		name string
		step Step
		want bool
	}{
		{"a deny of a checkpoint cause, after green", Step{Expect: "deny", Cause: "untested-change", After: "green"}, true},
		{"over-implemented after red", Step{Expect: "deny", Cause: "over-implemented", After: "red"}, true},
		{"an allow", Step{Expect: "allow", Cause: "untested-change", After: "green"}, false},
		{"pending", Step{Expect: "deny", Cause: "untested-change", After: "green", Pending: "#1"}, false},
		{"a cause no checkpoint gives", Step{Expect: "deny", Cause: "test-passes", After: "green"}, false},
		{"after red", Step{Expect: "deny", Cause: "untested-change", After: "red"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := c.step.Replayed(); got != c.want {
				t.Errorf("Replayed() = %v, want %v", got, c.want)
			}
		})
	}
}
