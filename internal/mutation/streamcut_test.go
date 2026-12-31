package mutation

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// streamCutPassOne is cutPassOne whose helper runs send each verdict as a
// stream event (#1811), with a line of the report in the field "is".
type streamCutPassOne struct{ cutPassOne }

func (p streamCutPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return streamCutPassOneRun{p.cutPassOne.PassOneFor(run).(cutPassOneRun)}
}

type streamCutPassOneRun struct{ cutPassOneRun }

func (streamCutPassOneRun) StreamsEvents() {}

func (streamCutPassOneRun) CutReport(b []byte) []byte {
	var report []byte
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var verdict struct{ Is string }
		if d.Decode(&verdict) != nil {
			return nil // each line that arrived is whole JSON
		}
		report = append(report, verdict.Is+"\n"...)
	}
	return report
}

// A pass-one run that is cut keeps the verdicts of the lines that arrived on
// its stdout (#1811, Q142), and only the other mutants go to their own runs. A
// line that is no verdict is skipped and counted. The torn tail counts for
// nothing, and so does the verdicts file. A run that is cut before its first
// verdict leaves each mutant to its own run.
func TestCaughtInPassOneStreamCut(t *testing.T) {
	root := caughtInRoot(t)
	weak, add := []lang.Unit{{Package: ".", Test: "test_weak"}}, []lang.Unit{{Package: ".", Test: "test_add"}}
	units := map[string][]lang.Unit{"m1": weak, "m2": add, "m3": weak, "m4": add}
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2"), caughtInMutant("m3"), caughtInMutant("m4")}
	for name, tc := range map[string]struct {
		script                              string
		want                                []bool
		killed, survived, removed, fallback float64
		skipped                             any // the count in the log; nil: no line
	}{
		"amid its verdicts": {`printf 'k m4\n' > verdicts
echo '{"verdict":{"is":"r m3"}}'
echo '{"verdict":{"is":"k m1"}}'
echo '{"verdict":{"is":"torn"'
echo '{"verdict":3}'
echo '{"verdict":{"is":"s m2"}}'
printf '{"verdict":{"is":"k m4"}}'
sleep 30`, []bool{true, false, true, true}, 1, 1, 1, 1, 2.0},
		"before a verdict": {`printf 'k m1\n' > verdicts; sleep 30`, []bool{false, true, false, true}, 0, 0, 0, 4, nil},
	} {
		t.Run(name, func(t *testing.T) {
			c := runner.LoadConfig()
			c.PassOne = true
			c.MutationTimeout = 2 * time.Second
			c.KillGrace = time.Millisecond
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			got, problem := caughtWithCPU(git.Adapter{}, streamCutPassOne{cutPassOne{newCaughtPassOne(tc.script)}}, c, map[string]string{".": "."}, root, nil, mutants, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

			if problem != "" || !slices.Equal(got, tc.want) {
				t.Errorf("caught %v, problem %q; want %v", got, problem, tc.want)
			}
			lines := metricsNamed(t, c.Metrics, "pass 1 caught")
			if len(lines) != 1 {
				t.Fatalf("%d pass 1 caught lines; want 1", len(lines))
			}
			if l := lines[0]; l["killed"] != tc.killed || l["survived"] != tc.survived || l["removed"] != tc.removed || l["fallback"] != tc.fallback || l["problem"] == "" {
				t.Errorf("line %v; want %v killed, %v survived, %v removed, %v fallback and the cut as problem", l, tc.killed, tc.survived, tc.removed, tc.fallback)
			}
			skipped := metricsNamed(t, c.Metrics, "pass 1 skipped lines")
			if tc.skipped == nil && len(skipped) != 0 || tc.skipped != nil && (len(skipped) != 1 || skipped[0]["lines"] != tc.skipped) {
				t.Errorf("skipped %v, want a count of %v", skipped, tc.skipped)
			}
		})
	}
}

// The verdicts of a cut run are not stored (#1811, Q142): the next check on
// the same store asks the helper again.
func TestCaughtStoresNoStreamCut(t *testing.T) {
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	c.MutationTimeout = 2 * time.Second
	c.KillGrace = time.Millisecond
	l := newCaughtPassOne(`echo '{"verdict":{"is":"k m1"}}'; sleep 30`)

	for i := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
		got, problem := caughtWithCPU(git.Adapter{}, streamCutPassOne{cutPassOne{l}}, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return []lang.Unit{{Package: ".", Test: "test_weak"}} })
		if problem != "" || !slices.Equal(got, []bool{true}) {
			t.Errorf("check %d: caught %v, problem %q; want [true] from the verdict that arrived", i+1, got, problem)
		}
	}

	if hits := caughtStoreHits(t, c); len(*l.runs) != 2 || len(hits) != 0 {
		t.Errorf("%d helper runs, store hits %v; want 2 and none", len(*l.runs), hits)
	}
}
