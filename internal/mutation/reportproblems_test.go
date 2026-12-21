package mutation

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// reportAt is a mutation run of argv, with its report at report.
type reportAt struct {
	lang.Language
	argv   []string
	report string
}

func (r reportAt) Mutation(string, []string) ([]string, string) { return r.argv, r.report }

// Each way Report fails before the tool's report is read is a problem that
// says which: no shadow copy, an old report that can't be cleared, a run
// that does not start.
func TestReportProblems(t *testing.T) {
	for _, tc := range []struct {
		name   string
		argv   []string
		report string
		noTemp bool
		want   string
	}{
		{"no shadow copy", []string{"true"}, "report", true, "could not copy the project"},
		{"an old report that can't be cleared", []string{"true"}, "out", false, "todd could not clear the mutation report ("},
		{"a run that does not start: an argument the OS can't pass", []string{"true\x00"}, "report", false, "check TODD_EXEC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "out/old": "x\n"})
			c := runner.Config{MutationTimeout: time.Minute}
			if tc.noTemp {
				t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
			}

			_, problem := Report(toddignore.VCS, toy.Toy{}, reportAt{argv: tc.argv, report: tc.report}, c, root, ".", nil, nil)

			if !strings.Contains(problem, tc.want) {
				t.Errorf("problem %q, want %q", problem, tc.want)
			}
		})
	}
}
