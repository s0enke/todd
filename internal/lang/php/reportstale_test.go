package php

import "testing"

// An Infection log the project holds from an earlier run is no report: a run
// that writes none of its own fails, in diff mode too, where a log ends the
// run before its stand-in (#1810).
func TestMutationIgnoresAnOldLog(t *testing.T) {
	whole, _ := PHP{}.Mutation("src", nil)
	diff, _ := PHP{}.DiffMutation("src")
	for name, argv := range map[string][]string{"whole": whole, "diff": diff} {
		old := append([]string{"sh", "-c", `echo '{"escaped": []}' > .todd-infection.log; exec "$@"`, "sh"}, argv...)

		if out, err := infectionRun(t, old, ""); err == nil {
			t.Errorf("%s: exit 0 with stdout %q, want a failed run", name, out)
		}
	}
}
