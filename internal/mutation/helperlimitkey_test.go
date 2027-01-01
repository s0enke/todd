package mutation

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// limitInArgv is a mutator whose run of some tests has their names and its
// limit in its argv, as Go's has.
type limitInArgv struct{ lang.Language }

func (limitInArgv) TestsMutation(_ string, _, tests []string, limit time.Duration) ([]string, string) {
	return []string{"true", limit.String(), strings.Join(tests, "|")}, "report"
}

// The pass-one helper's store key holds the run's test selection and no
// limit (#1743, #1096): a limit 22 s, then 23 s, is one key; another
// selection with the same limit is another (#1237).
func TestSetByKeysTheHelperWithNoLimit(t *testing.T) {
	unit := func(test string, took time.Duration) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: took}
	}
	for name, tc := range map[string]struct {
		second []lang.Unit
		asked  []string
	}{
		"the limit moves by a second": {[]lang.Unit{unit("test_add", 6500*time.Millisecond)}, []string{"miss pass-one helper fp planned", "hit pass-one helper fp planned"}},
		"another selection":           {[]lang.Unit{unit("test_add", 5*time.Second), unit("test_sub", time.Second)}, []string{"miss pass-one helper fp planned", "miss pass-one helper fp planned"}},
	} {
		t.Run(name, func(t *testing.T) {
			root, dir := fixture.Committed(t, toolRoot), t.TempDir()
			var got lang.PassOneRun
			base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
			l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "exit 3"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
			var heard domaineventtest.Memory
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
			c.Events = &heard
			for _, units := range [][]lang.Unit{{unit("test_add", 6*time.Second)}, tc.second} {
				c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
				cov := lang.CoverageMap{Units: units, Packages: map[string]string{".": "."}}
				s := BoundSelection(testruntest.MapOf(cov), limitInArgv{l}, c, root, nil, SelectionFacts{})

				if _, problem := setByAnswering(l, s, c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
					t.Fatal(problem)
				}
			}

			if asked := reportsAsked(&heard); !slices.Equal(asked, tc.asked) {
				t.Errorf("asked %q, want %q", asked, tc.asked)
			}
		})
	}
}
