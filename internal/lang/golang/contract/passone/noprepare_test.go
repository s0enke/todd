package passone

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A run through the pass-one helper takes its limits from the
// test run port's answer (#1790), so no prepare run comes before it: neither
// for a whole package nor for selected tests. Its detected and survived
// mutants are those of the wrapper, which keeps its prepare run.
func TestHelperRunHasNoPrepareRun(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\tif a > 100 {\n\t\treturn b\n\t}\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"sub\")\n\t}\n}\n",
	})
	l := golang.Go{}
	a := runwire.Maps(runwire.Kept, git.Adapter{}, l, runner.ConfigFrom([]string{"GOFLAGS="})).Map(testrun.MapQ{Root: root})
	if a.Problem != "" {
		t.Fatal(a.Problem)
	}
	for _, tc := range []struct {
		name  string
		cov   lang.CoverageMap
		funcs []string
	}{
		{"whole package", lang.CoverageMap{}, nil},
		{"selected tests", a.Map, []string{"Add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			run := func(mode string) (detected, survived map[lang.Mutant]bool, planned domainevent.PassOneRunPlanned) {
				t.Helper()
				heard := &domaineventtest.Memory{}
				c := runner.ConfigFrom([]string{"TODD_PASS_ONE=" + mode, "GOFLAGS="})
				c.Events = heard
				detected = map[lang.Mutant]bool{}
				parse := func(b []byte) ([]lang.Mutant, error) {
					killed, err := l.ParseMutation(b)
					for _, m := range killed {
						detected[m] = true
					}
					if err != nil {
						return nil, err
					}
					return l.ParseSurvivors(b)
				}
				survived, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, mutation.BoundSelection(testruntest.MapOf(tc.cov), l, c, root, nil, mutation.SelectionFacts{}), c, parse, root, "calc", nil, tc.funcs)
				if problem != "" {
					t.Fatal(problem)
				}
				if whole := eventsOf[domainevent.TestsSelected](heard); tc.funcs != nil && len(whole) != 0 {
					t.Errorf("the run of selected tests ran the whole package: %+v", whole)
				}
				for _, p := range eventsOf[domainevent.PassOneRunPlanned](heard) {
					if p.Path == mode {
						return detected, survived, p
					}
				}
				t.Fatalf("no pass 1 run through the %s", mode)
				return nil, nil, domainevent.PassOneRunPlanned{}
			}

			detected, survived, planned := run("helper")
			wantDetected, wantSurvived, wrapperPlanned := run("wrapper")

			wantPrepareRunOnlyInWrapper(t, planned, wrapperPlanned)
			wantWrappersMutants(t, detected, wantDetected, survived, wantSurvived)
		})
	}
}

func wantPrepareRunOnlyInWrapper(t *testing.T, planned, wrapperPlanned domainevent.PassOneRunPlanned) {
	if planned.Preamble != nil || planned.PreambleWhy != "" {
		t.Errorf("the helper's run has a prepare run: %+v", planned)
	}
	if wrapperPlanned.Preamble == nil {
		t.Errorf("the wrapper's run has no prepare run: %+v", wrapperPlanned)
	}
}

// wantWrappersMutants wants the helper's detected and survived mutants to be
// the wrapper's, some of each.
func wantWrappersMutants(t *testing.T, detected map[lang.Mutant]bool, wantDetected map[lang.Mutant]bool, survived map[lang.Mutant]bool, wantSurvived map[lang.Mutant]bool) {
	if len(detected) == 0 || !maps.Equal(detected, wantDetected) {
		t.Errorf("detected by mutator: %v, want the wrapper's %v, some", byMutator(detected), byMutator(wantDetected))
	}
	if len(survived) == 0 || !maps.Equal(survived, wantSurvived) {
		t.Errorf("survived by mutator: %v, want the wrapper's %v, some", byMutator(survived), byMutator(wantSurvived))
	}
}

// A mutant that the helper could not confirm reruns alone at the answer's
// limit (#1790): it hangs, ends there and counts as detected. The rerun has
// no timing run and no wrapper check of its own, so no unmutated run of the
// tests comes after the first mutated one. The fixture's test logs which of
// the two each run is; the mutant that makes Next go back is killed by a
// signal in its first run, as by the OOM killer, and hangs from then on.
func TestHangingRerunAloneEndsAtTheAnswersLimit(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "runs")
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go": "package calc\n\nfunc Next(i int) int {\n\treturn i + 1\n}\n",
		"calc/calc_test.go": `package calc

import (
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

const log = "` + log + `"

func TestNext(t *testing.T) {
	before, _ := os.ReadFile(log)
	f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	switch Next(5) {
	case 6:
		f.WriteString("unmutated\n")
	case 4:
		f.WriteString("back\n")
		if !strings.Contains(string(before), "back\n") {
			syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
		time.Sleep(time.Hour)
	default:
		f.WriteString("other\n")
		t.Fatal("next")
	}
}
`,
	})
	l := golang.Go{}
	heard := &domaineventtest.Memory{}
	c := runner.ConfigFrom([]string{"TODD_PASS_ONE=helper", "GOFLAGS="})
	c.Events = heard

	detected, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, mutation.BoundSelection(testruntest.MapOf(lang.CoverageMap{}), l, c, root, nil, mutation.SelectionFacts{}), c, l.ParseMutation, root, "calc", nil, nil)
	if problem != "" {
		t.Fatal(problem)
	}

	reruns := eventsOf[domainevent.MutantRerunAlone](heard)
	if len(reruns) != 1 || !reruns[0].Detected || !reruns[0].TimedOut {
		t.Fatalf("reruns alone %+v; want one, detected by its timeout", reruns)
	}
	ids := map[string]bool{}
	for m := range detected {
		ids[m.ID] = true
	}
	if !ids[reruns[0].ID] {
		t.Errorf("detected by mutator: %v; want the rerun's mutant %v in it", byMutator(detected), reruns[0].ID)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	unmutated, mutated, _ := strings.Cut(string(b), "back\n")
	if !strings.Contains(unmutated, "unmutated\n") || strings.Contains(mutated, "unmutated\n") || strings.Count(mutated, "back\n") != 1 {
		t.Errorf("runs of the test:\n%s\nwant unmutated runs only before the first mutant, and one rerun of it", b)
	}
}
