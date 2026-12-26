package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A run that names no report file answers on stdout (#1809): the report is
// its stdout. A run that names one answers in that file, whatever it prints.
// A failed run is a problem in both, whatever it answered.
func TestReportOnStdout(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ report, script, want, wantProblem string }{
		{"", "echo log >&2; echo new", "new\n", ""},
		{"", "echo new; echo boom >&2; exit 3", "", "the mutation tool failed (exit 3): boom"},
		{"named", "echo log; echo new > named", "new\n", ""},
		{"named", "echo log; echo new > named; echo boom >&2; exit 3", "", "the mutation tool failed (exit 3): boom"},
	} {
		root := fixture.Committed(t, toolRoot)
		c := runner.Config{MutationTimeout: time.Minute}

		b, problem := Report(git.Adapter{}, toy.Toy{}, reportAt{argv: []string{"sh", "-c", tc.script}, report: tc.report}, c, root, ".", nil, nil)

		if string(b) != tc.want || problem != tc.wantProblem {
			t.Errorf("%s: report %q, problem %q; want %q, %q", tc.script, b, problem, tc.want, tc.wantProblem)
		}
	}
}
