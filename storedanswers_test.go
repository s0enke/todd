package todd_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// storedToy is toy with a fingerprint and test ids, so the detection map
// keeps its answers.
type storedToy struct{ toy.Toy }

func (storedToy) Fingerprint() []string { return []string{"echo", "stored toy"} }

func (storedToy) TestIDs(pkg, _ []lang.Shape) map[string]string {
	ids := map[string]string{}
	for _, s := range pkg {
		for name, f := range s.Funcs {
			if strings.HasPrefix(name, "test_") {
				ids[name] = f.Body
			}
		}
	}
	return ids
}

// MutantReads says of each mutant of report that its run read nothing
// (#2068), so the answers have the key of the reach. This is a claim and no
// measurement: toy does not trace its mutant runs. The comparison with an
// empty store finds a claim that matters.
func (s storedToy) MutantReads(report []byte) map[string]*lang.Reads {
	killed, _ := s.ParseMutation(report)
	survived, _ := s.ParseSurvivors(report)
	reads := map[string]*lang.Reads{}
	for _, m := range slices.Concat(killed, survived) {
		reads[m.ID] = &lang.Reads{}
	}
	return reads
}

// noMutantReads is storedToy without a record of any mutant run, which is
// the truth about toy.
type noMutantReads struct{ storedToy }

func (noMutantReads) MutantReads([]byte) map[string]*lang.Reads { return nil }

// blindToQ is storedToy that does not tell that p's tests reach package q:
// its listing lacks q, and so do the lines p's units ran and the files they
// read. Each of the three alone keeps q's files in p's key.
type blindToQ struct{ storedToy }

func (b blindToQ) TestDepDirs(stdout []byte, dir string) (map[string]bool, error) {
	dirs, err := b.storedToy.TestDepDirs(stdout, dir)
	if dir == "p" {
		delete(dirs, "q")
	}
	return dirs, err
}

func (b blindToQ) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := b.storedToy.ParseUnits(stdout)
	inQ := func(file string) bool { return file == "q" || strings.HasPrefix(file, "q/") }
	for i, u := range m.Units {
		if u.Package != "p" {
			continue
		}
		m.Units[i].Ran = slices.DeleteFunc(u.Ran, func(b lang.Block) bool { return inQ(b.File) })
		if u.Read != nil {
			u.Read.Files = slices.DeleteFunc(u.Read.Files, inQ)
			u.Read.Dirs = slices.DeleteFunc(u.Read.Dirs, inQ)
			u.Read.Stats = slices.DeleteFunc(u.Read.Stats, inQ)
		}
	}
	return m, err
}

// The answers the detection map keeps under the key of what a package's
// tests reach stay right (#1391, Q94): after each step of these scenarios,
// pass one with the answers of the steps before gives the mutants it gives
// with an empty store. They are the toy scenarios with a tested package
// below the root, as the root package keeps the whole tree's key, and those
// that change the tests beside an answer that names one (#2133).
// reach/mutant-reads-another-file is left out: the claim of storedToy that a
// mutant reads nothing is wrong there (#2068), see
// TestStoredAnswersOfAMutantRecordThatLiesDiffer.
func TestStoredAnswersEqualRecomputed(t *testing.T) {
	for _, id := range []string{
		"amber/failing-test-beside-a-passing-one",
		"amber/new-package",
		"reach/file-read-as-text-changes",
		"reach/linked-package-changes",
		"red/breaks-passing-build-elsewhere",
		"red/outside-in",
		"refactor/edit-test-beside-catching-test",
		"refactor/merge-tests-into-table",
		"refactor/move-test",
		"refactor/panicking-test-beside-catching-test",
		"refactor/remove-redundant-check",
		"refactor/split-test",
	} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			stale, reused := staleAnswers(t, storedToy{}, id)
			for _, s := range stale {
				t.Error(s)
			}
			if strings.HasPrefix(id, "reach/") && reused == 0 {
				t.Error("no answer was reused under the reach's key, so the scenario shows nothing")
			}
		})
	}
}

// The comparison finds a stale answer: a reach that lacks one package gives
// one in each scenario where that package changes what p's tests detect.
func TestStoredAnswersOfAReachThatLacksAPackageDiffer(t *testing.T) {
	for _, id := range []string{"reach/file-read-as-text-changes", "reach/linked-package-changes"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			if stale, _ := staleAnswers(t, blindToQ{}, id); len(stale) == 0 {
				t.Error("no stale answer found")
			}
		})
	}
}

// sameIDs is storedToy whose test ids never change, so an answer that names
// a test holds after an edit of that test.
type sameIDs struct{ storedToy }

func (s sameIDs) TestIDs(pkg, tests []lang.Shape) map[string]string {
	ids := s.storedToy.TestIDs(pkg, tests)
	for name := range ids {
		ids[name] = "same"
	}
	return ids
}

// The comparison finds a stale answer that names its test (#2133): the
// denied step takes the check out of the catching test.
func TestStoredAnswersOfTestIDsThatNeverChangeDiffer(t *testing.T) {
	t.Parallel()
	if stale, _ := staleAnswers(t, sameIDs{}, "refactor/edit-test-beside-catching-test"); len(stale) == 0 {
		t.Error("no stale answer found")
	}
}

// The comparison finds a record that lies (#2068): a mutant of p reads a file
// of q, and its record says that it read nothing. Without a record the answers
// have the key of the whole tree and stay right.
func TestStoredAnswersOfAMutantRecordThatLiesDiffer(t *testing.T) {
	t.Parallel()
	const id = "reach/mutant-reads-another-file"
	if stale, _ := staleAnswers(t, storedToy{}, id); len(stale) == 0 {
		t.Error("no stale answer found")
	}
	stale, reused := staleAnswers(t, noMutantReads{}, id)
	for _, s := range stale {
		t.Error("without a record: " + s)
	}
	if reused != 0 {
		t.Errorf("without a record: %d answers reused under the reach's key, want none", reused)
	}
}

// staleAnswers plays scenario id and asks pass one for every function,
// before the first step, after each, and with the change of each denied edit:
// once with one store for the whole scenario, once with an empty one. It gives a line per tree where the two
// differ, and how many answers were reused under the reach's key. A tree
// whose coverage map does not build has no answers.
func staleAnswers(t *testing.T, l lang.Language, id string) (stale []string, reused int) {
	t.Helper()
	sc := readScenario(t, id)
	dir, fx := scenarioRepo(t, "toy", id, sc)
	kept := runner.LoadConfig()
	kept.Cache, kept.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")

	compare := func(when string) {
		empty := runner.LoadConfig()
		empty.Cache = t.TempDir()
		empty.Outcomes = &runner.OutcomeCache{Lang: l, Root: dir}
		kept.Outcomes = &runner.OutcomeCache{Lang: l, Root: dir}
		cov, problem := testrun.UnitsMap(runner.Maps(gitAdapter, l, empty), dir, nil)
		if problem != "" {
			return
		}
		want := undetected(t, l, empty, empty, dir, cov)
		if got := undetected(t, l, empty, kept, dir, cov); !slices.Equal(got, want) {
			stale = append(stale, fmt.Sprintf("%s: undetected with the kept answers %v, recomputed %v", when, got, want))
		}
	}
	compare("at the start")
	for i, step := range sc.Steps {
		switch {
		case step.Kind == "commit":
			commit(t, dir)
		case step.Lands():
			land(t, dir, fx.Steps[i])
		case step.Kind == "edit":
			// A denied edit is in the tree while todd judges it, then taken back.
			path := filepath.Join(dir, fx.Steps[i].File)
			old, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			land(t, dir, fx.Steps[i])
			compare(fmt.Sprintf("with the denied step %d (%s)", i+1, step.Does))
			write(t, path, string(old))
		}
		compare(fmt.Sprintf("after step %d (%s)", i+1, step.Does))
	}
	return stale, reachHits(t, kept.Metrics)
}

// undetected are the ids of the mutants of dir's functions that no passing
// test of their package detects, by pass one under c. The facts about the
// tree come from runs under facts, so c's store holds only answers.
func undetected(t *testing.T, l lang.Language, facts, c runner.Config, dir string, cov lang.CoverageMap) []string {
	t.Helper()
	targets := map[string]cycle.Target{}
	var file, content string // any production file as it is: the listing is of the tree
	for path, src := range snapshot(t, dir) {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		if l.Classify(rel) != lang.Production {
			continue
		}
		s, err := l.Shape([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		file, content = rel, src
		pkg := filepath.Dir(rel)
		targets[pkg] = cycle.Target{Funcs: slices.Sorted(slices.Values(append(targets[pkg].Funcs, slices.Collect(maps.Keys(s.Funcs))...)))}
	}
	passing := []lang.UnitID{}
	for _, u := range cov.Units {
		if !u.Failed {
			passing = append(passing, lang.UnitID{u.Package, u.Test})
		}
	}
	reach, built := mutation.ListReachBuiltBy(gitAdapter, l, facts, dir, file, content, slices.Collect(maps.Keys(targets)))
	sel := mutation.BoundSelection(testruntest.MapOf(cov), l, c, dir, nil, mutation.SelectionFacts{Passing: passing, Reach: reach, Built: built})
	ms, problem := mutation.PassOneMappedBy(gitAdapter, targets, l, sel, c, dir, nil, func(lang.Mutant) bool { return true })
	if problem != "" {
		t.Fatal(problem)
	}
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.ID
	}
	slices.Sort(ids)
	return ids
}

// reachHits counts the detection map's hits under the reach's key in the
// metrics file at path; none without a file.
func reachHits(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Store, Key string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "store hit" && rec.Store == "map pass one" && rec.Key == "reach" {
			n++
		}
	}
	return n
}
