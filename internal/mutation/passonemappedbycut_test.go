package mutation

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// cutAlonePassOne is a waitingPassOne whose rerun alone fails. Its tests
// have a CPU time, so its runs take the helper; ran keeps the functions of
// each helper run but the reruns alone.
type cutAlonePassOne struct {
	waitingPassOne
	ran *[][]string
}

func (l cutAlonePassOne) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := l.waitingPassOne.ParseUnits(stdout)
	for i := range m.Units {
		m.Units[i].CPU = time.Second
	}
	return m, err
}

func (l cutAlonePassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	if run.Reruns == "alone" {
		return resolveRun{script: "echo cut >&2; exit 3"}
	}
	return countedRun{l.waitingPassOne.PassOneFor(run), l.ran}
}

// MutantReads says that the runs of each mutant read nothing (#2068).
func (l cutAlonePassOne) MutantReads(report []byte) map[string]*lang.Reads {
	return nothingRead(l, report)
}

// countedRun keeps the functions of each of its runs in ran.
type countedRun struct {
	lang.Language
	ran *[][]string
}

func (r countedRun) Mutation(dir string, funcs []string) ([]string, string) {
	*r.ran = append(*r.ran, funcs)
	return r.Language.Mutation(dir, funcs)
}

// PassOneMappedBy hands the store of the finished functions down to the
// helper's run (#2141): after a run whose rerun alone was cut, the next one
// runs only the function with the timed-out mutant.
func TestPassOneMappedByKeepsTheFinishedFunctionsOfACutRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": waitingCalc, "calc_test.toy": ". ./calc.toy\ntest_calc() {\n\t:\n}\n"})
	var ran [][]string
	l := cutAlonePassOne{waitingPassOne{full: waitingRecords}, &ran}
	c := runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.PassOne, c.Cache = time.Minute, time.Minute, true, t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add", "mul", "sub"}}}

	for range 2 {
		_, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, l, plainSelection(l, c, root), c, root, map[string]string{}, func(lang.Mutant) bool {
			return true
		})
		if !strings.Contains(problem, "cut") {
			t.Fatalf("problem %q; want the rerun's", problem)
		}
	}

	if want := [][]string{{"add", "mul", "sub"}, {"mul"}}; !reflect.DeepEqual(ran, want) {
		t.Errorf("helper runs of %v; want %v", ran, want)
	}
}
