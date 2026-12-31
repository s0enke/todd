package todd_test

import (
	"bytes"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// helpedToy is storedToy with a pass-one helper that judges each mutant that
// todd gives it, with toy's own mutation runner, against the tests that todd
// gives the mutant. partial grows with each read of the report of a run that
// todd gave only some of the mutants of its functions.
type helpedToy struct {
	storedToy
	partial *atomic.Int64
}

func (l helpedToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := l.storedToy.ParseUnits(stdout)
	for i := range m.Units {
		m.Units[i].CPU = time.Second // todd starts the helper only with CPU times
	}
	return m, err
}

func (helpedToy) Parts(_ []byte, n int) ([]map[string]string, error) {
	return make([]map[string]string, n), nil
}

func (helpedToy) Part(argv []string) []string { return argv }

func (helpedToy) PassOneFingerprint() string { return "helped toy" }

func (l helpedToy) PassOneFor(run lang.PassOneRun) lang.Language { return helpedRun{l.storedToy, run} }

func (l helpedToy) PassOneStats(report []byte) lang.PassOneStats {
	if bytes.Contains(report, []byte("partial\n")) {
		l.partial.Add(1)
	}
	return lang.PassOneStats{}
}

// helpedRun is the helper's run.
type helpedRun struct {
	storedToy
	run lang.PassOneRun
}

// Mutation runs toy's mutation runner once for each choice of tests and
// keeps the records of the mutants that have this choice. A "partial" line
// says that the functions have a mutant that todd did not give.
func (r helpedRun) Mutation(dir string, funcs []string) ([]string, string) {
	const report = ".todd-helped-toy"
	ids := map[string]string{} // by the tests, space-separated
	all := " "
	for _, pm := range r.run.Mutants {
		tests := strings.Join(pm.Tests, " ")
		if pm.Tests != nil && tests == "" {
			tests = "-" // a name no test has: toy runs every test for none
		}
		ids[tests] += " " + pm.Mutant.ID + " "
		all += pm.Mutant.ID + " "
	}
	script := ": > " + report + "\n"
	for _, tests := range slices.Sorted(maps.Keys(ids)) {
		of := ids[tests]
		argv, out := r.TestsMutation(dir, funcs, strings.Fields(tests), 0)
		script += quoted(argv) + "\n" +
			"awk -v ids=" + quoted([]string{of}) + ` 'index(ids, " " $2 ":" $3 " ")' ` + out + " >> " + report + "\n" +
			"awk -v ids=" + quoted([]string{all}) + ` '!index(ids, " " $2 ":" $3 " ") { print "partial" }' ` + out + " >> " + report + "\n"
	}
	return []string{"bash", "-c", script}, report
}

// quoted is argv as words of a shell script.
func quoted(argv []string) string {
	words := make([]string, len(argv))
	for i, a := range argv {
		words[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(words, " ")
}

// A partial run gives the verdicts of a whole one (#2135): after each edit of
// the tests, pass one with the answers of the edits before gives the mutants
// that it gives with an empty store, where the function runs whole. The
// function has three mutants (lines 3, 4 and 6); a function of the corpus has
// one, so its runs are never partial.
func TestPartialRunsEqualWholeRuns(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the coverage maps go to the user's cache
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const (
		plus      = "test_plus() {\n\t[ \"$(sign 1)\" = plus ]\n}\n"
		plusRuns  = "test_plus() {\n\tsign 1 > /dev/null\n}\n"
		minus     = "test_minus() {\n\t[ \"$(sign -1)\" = minus ]\n}\n"
		minusRuns = "test_minus() {\n\tsign -1 > /dev/null\n}\n"
	)
	var partial atomic.Int64
	l := helpedToy{partial: &partial}
	dir := gitRepo(t, map[string]string{
		"sign.toy":      "sign() {\n\tif [ \"$1\" -lt 0 ]; then\n\t\techo minus\n\t\treturn\n\tfi\n\techo plus\n}\n",
		"sign_test.toy": ". ./sign.toy\n" + plus,
	})
	kept := runner.LoadConfig()
	kept.Cache, kept.PassOne = t.TempDir(), true
	for _, step := range []struct {
		does, tests string
		undetected  []string
		partial     bool
	}{
		{"at the start", plus, []string{"sign.toy:3", "sign.toy:4"}, false},
		{"a new test catches nothing", plus + minusRuns, []string{"sign.toy:3", "sign.toy:4"}, true},
		{"the new test catches two mutants", plus + minus, nil, true},
		{"the other test catches nothing", plusRuns + minus, []string{"sign.toy:6"}, true},
		{"the test of two mutants is gone", plusRuns, []string{"sign.toy:3", "sign.toy:4", "sign.toy:6"}, true},
		{"both tests catch again", plus + minus, nil, false},
	} {
		write(t, filepath.Join(dir, "sign_test.toy"), ". ./sign.toy\n"+step.tests)
		empty := runner.LoadConfig()
		empty.Cache, empty.PassOne = t.TempDir(), true
		empty.Outcomes = &runner.OutcomeCache{Lang: l, Root: dir}
		kept.Outcomes = &runner.OutcomeCache{Lang: l, Root: dir}
		cov, problem := testrun.UnitsMap(runwire.Maps(runwire.Kept, gitAdapter, l, empty), dir, nil)
		if problem != "" {
			t.Fatal(problem)
		}
		if whole := undetected(t, l, empty, empty, dir, cov); !slices.Equal(whole, step.undetected) {
			t.Errorf("%s: undetected by a whole run %v, want %v", step.does, whole, step.undetected)
		}
		before := partial.Load()
		if got := undetected(t, l, empty, kept, dir, cov); !slices.Equal(got, step.undetected) {
			t.Errorf("%s: undetected with the kept answers %v, want %v", step.does, got, step.undetected)
		}
		if ran := partial.Load() > before; ran != step.partial {
			t.Errorf("%s: a partial run: %v, want %v", step.does, ran, step.partial)
		}
	}
}
