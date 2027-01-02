package runner

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

// A run that fails emits the last 50 lines of its stderr, with its argv, as a
// tool run does (#940): the deny's tail is three lines, too few to name a
// failed test. A run that passes emits none.
func TestRunLimitedLogsTheTail(t *testing.T) {
	lines := `i=1; while [ $i -le 60 ]; do echo line$i >&2; i=$((i+1)); done`
	var want []string
	for i := 11; i <= 60; i++ {
		want = append(want, fmt.Sprintf("line%d", i))
	}
	for _, tc := range []struct {
		name, script string
		logged       bool
	}{
		{"exit 1 after printing", "echo out; " + lines + "; exit 1", true},
		{"exit 1, nothing printed", lines + "; exit 1", true},
		{"exit 0", lines, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var heard domaineventtest.Memory
			argv := []string{"sh", "-c", tc.script}

			_, _ = Exec{Events: &heard}.RunLimited(t.TempDir(), time.Minute, argv)

			var kept []domainevent.ToolStderrKept
			if tc.logged {
				kept = []domainevent.ToolStderrKept{{Argv: []string{"sh", "-c", tc.script}, Stderr: want}}
			}
			if got := eventsOf[domainevent.ToolStderrKept](&heard); !reflect.DeepEqual(got, kept) {
				t.Errorf("kept stderr %+v, want %+v: lines 11 to 60 and the argv of a failed run", got, kept)
			}
		})
	}
}
