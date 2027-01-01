package mutation

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// streamReport is a mutation run that names no report file and sends stream
// events (#1812). Its CutReport marks the verdicts that it got.
type streamReport struct{ reportAt }

func (streamReport) StreamsEvents() {}

func (streamReport) CutFile() string { return "verdicts" }

func (streamReport) CutReport(verdicts []byte) []byte { return append([]byte("cut: "), verdicts...) }

// The report of a stream run is the one of its report line (#1812). A run that
// exits 0 without one is a problem, and so is one whose report is no record. A
// run that fails or that is cut gives its own problem, also after a report
// line; the cut one keeps its verdicts.
func TestReportOfAStreamRun(t *testing.T) {
	t.Parallel()
	const verdict, report = `echo '{"verdict":{"is":"k m1"}}'; `, `echo '{"report":{"Killed":[1]}}'; `
	const none = "todd could not read the mutation report (the run sent none)"
	for name, tc := range map[string]struct {
		script, want, problem string
	}{
		"a report line":              {verdict + report, `{"Killed":[1]}`, ""},
		"no report line":             {verdict, "", none},
		"a report that is no record": {verdict + `echo '{"report":3}'`, "", none},
		"failed after a report line": {verdict + report + `echo boom >&2; exit 3`, "", "the mutation tool failed (exit 3): boom"},
		"cut after a report line":    {verdict + report + `sleep 30`, "cut: {\"is\":\"k m1\"}\n", "the mutation run took longer than TODD_MUTATION_TIMEOUT (2s)"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := runner.Config{MutationTimeout: 2 * time.Second, Exec: runner.Exec{KillGrace: time.Millisecond}}
			run := streamReport{reportAt{argv: []string{"sh", "-c", tc.script}}}

			b, problem := reportCut(git.Adapter{}, toy.Toy{}, run, c, fixture.Committed(t, toolRoot), "calc", nil, nil)

			if string(b) != tc.want || strings.TrimSpace(problem) != tc.problem {
				t.Errorf("report %q, problem %q; want %q, %q", b, problem, tc.want, tc.problem)
			}
		})
	}
}
