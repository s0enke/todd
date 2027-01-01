package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// cutPassOne is caughtPassOne whose helper runs write each verdict to the
// file "verdicts" as they have it (#1732), in the report's own lines, and
// whose stats name a type-check removal by an "r <id>" line.
type cutPassOne struct{ caughtPassOne }

func (p cutPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return cutPassOneRun{p.caughtPassOne.PassOneFor(run).(caughtPassOneRun)}
}

func (cutPassOne) PassOneStats(b []byte) lang.PassOneStats {
	var s lang.PassOneStats
	for _, m := range statusIDs(b, "r") {
		s.TypeCheckRemovedMutants = append(s.TypeCheckRemovedMutants, lang.PassOneRemoved{ID: m.ID})
	}
	return s
}

// cutPassOneRun is cutPassOne's helper run.
type cutPassOneRun struct{ caughtPassOneRun }

func (cutPassOneRun) CutFile() string { return "verdicts" }

func (cutPassOneRun) CutReport(b []byte) []byte { return b }

// A pass-one run cut off at TODD_MUTATION_TIMEOUT keeps the verdicts its
// helper wrote before the cut (#1732): a mutant it named killed, survived
// or type-check removed is done with that verdict, and only the others go to
// their own runs. The "pass 1 caught" line counts them, with the cut as its
// problem. A cut with no verdict leaves each mutant to its own run, as a
// failed run does.
func TestCaughtInPassOneCut(t *testing.T) {
	root := caughtInRoot(t)
	weak, add := []lang.Unit{{Package: ".", Test: "test_weak"}}, []lang.Unit{{Package: ".", Test: "test_add"}}
	units := map[string][]lang.Unit{"m1": weak, "m2": add, "m3": weak, "m4": add}
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2"), caughtInMutant("m3"), caughtInMutant("m4")}
	for _, tc := range []struct {
		script                              string
		want                                []bool
		killed, survived, removed, fallback float64
	}{
		{"printf 'r m3\\nk m1\\ns m2\\n' > verdicts; sleep 30", []bool{true, false, true, true}, 1, 1, 1, 1},
		{"sleep 30", []bool{false, true, false, true}, 0, 0, 0, 4},
	} {
		c := runner.LoadConfig()
		c.PassOne = true
		c.MutationTimeout = 2 * time.Second
		c.KillGrace = time.Millisecond
		c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

		got, problem := caughtWithCPU(git.Adapter{}, cutPassOne{newCaughtPassOne(tc.script)}, c, map[string]string{".": "."}, root, nil, mutants, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

		if problem != "" || !slices.Equal(got, tc.want) {
			t.Errorf("%s: caught %v, problem %q; want %v", tc.script, got, problem, tc.want)
		}
		lines := metricsNamed(t, c.Metrics, "pass 1 caught")
		if len(lines) != 1 {
			t.Fatalf("%s: %d pass 1 caught lines; want 1", tc.script, len(lines))
		}
		if l := lines[0]; l["killed"] != tc.killed || l["survived"] != tc.survived || l["removed"] != tc.removed || l["fallback"] != tc.fallback || l["problem"] == "" {
			t.Errorf("%s: line %v; want %v killed, %v survived, %v removed, %v fallback and the cut as problem", tc.script, l, tc.killed, tc.survived, tc.removed, tc.fallback)
		}
	}
}

// Report gives no report of a run cut off at TODD_MUTATION_TIMEOUT, also
// when its helper wrote verdicts (#1732): only Caught's pass one takes them,
// and the detection map gets no answer from them (#1605).
func TestReportOfACutRunIsNone(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.MutationTimeout = 2 * time.Second
	c.KillGrace = time.Millisecond
	l := streamCutPassOne{cutPassOne{newCaughtPassOne(`echo '{"verdict":{"is":"k m1"}}'; sleep 30`)}}

	b, problem := Report(git.Adapter{}, l, l.PassOneFor(lang.PassOneRun{}), c, root, ".", nil, nil)

	if b != nil || problem == "" {
		t.Errorf("report %q, problem %q; want none and the cut", b, problem)
	}
}
