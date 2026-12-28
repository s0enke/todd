package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// scriptedPassOne is a deferringPassOne whose helper runs script and whose
// stats name timedOut whatever the report, also for none.
type scriptedPassOne struct {
	deferringPassOne
	script   string
	timedOut []lang.Mutant
}

func (s scriptedPassOne) PassOneFor(lang.PassOneRun) lang.Language {
	return resolveRun{script: s.script}
}

func (s scriptedPassOne) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{TimedOut: s.timedOut}
}

func (scriptedPassOne) Mutation(string, []string) ([]string, string) {
	return []string{"true"}, "report"
}

// Planned: a mutant's rerun alone writes the file argvs and kills it.
func (s scriptedPassOne) Planned(argv []string, run lang.MutationRun) []string {
	if run.Mutant == "" {
		return argv
	}
	return []string{"sh", "-c", `echo ran > "$1"; echo "k $2" > report`, "sh", s.argvs, run.Mutant}
}

// The helper's report is known only when it read and a rerun alone follows
// (#2141): without a rerun the end of the run gives the same answers at
// once, and a helper run that failed has no report, which a parser could
// read as one without mutants.
func TestSetByAskingGivesTheReportOnlyBeforeARerunAlone(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		timedOut     []lang.Mutant
		want         []string // the reports known
		fails        bool
	}{
		{"unconfirmed", "printf 'k k1\\nu u1\\n' > report", nil, []string{"k k1\nu u1\n"}, false},
		{"no rerun", "printf 'e e1\\nk k1\\n' > report", nil, nil, false},
		{"failed run", "printf 'k k1\\n' > report; exit 3", []lang.Mutant{{ID: "t1"}}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, toolRoot)
			dir := t.TempDir()
			reran := filepath.Join(dir, "argvs") // written by a rerun alone
			var runs []lang.PassOneRun
			l := scriptedPassOne{deferringPassOne{preparingPassOne{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, reran}, filepath.Join(dir, "log"), "exit 3"}, nil}, &runs}, tc.script, tc.timedOut}
			c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
			units := []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second}}
			port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}}}
			var reports []string
			known := func(b []byte) {
				if _, err := os.Stat(reran); err == nil {
					t.Error("the report is known after the rerun alone; want before")
				}
				reports = append(reports, string(b))
			}

			_, problem := setByAsking(known, port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

			if (problem != "") != tc.fails {
				t.Errorf("problem %q; want one: %v", problem, tc.fails)
			}
			if !slices.Equal(reports, tc.want) {
				t.Errorf("reports known %q; want %q", reports, tc.want)
			}
			if _, err := os.Stat(reran); (err == nil) != (tc.want != nil) {
				t.Errorf("a rerun alone ran: %v; want %v", err == nil, tc.want != nil)
			}
		})
	}
}
