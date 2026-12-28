package mutation

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// typeChecked is ided whose pass-one report also lists the mutants its type
// check took out ("unbuilt" records); each is a killed one too.
type typeChecked struct{ ided }

func (typeChecked) PassOneFor(lang.PassOneRun) lang.Language { return nil }

func (typeChecked) PassOneStats(b []byte) lang.PassOneStats {
	var s lang.PassOneStats
	ms, _ := recordsOf(b, "unbuilt")
	for _, m := range ms {
		s.TypeCheckRemovedMutants = append(s.TypeCheckRemovedMutants, lang.PassOneRemoved{ID: m.ID})
	}
	return s
}

func (typeChecked) PassOneFingerprint() string { return "" }

const (
	answerCalc = "add() {\n\techo $(($1 + $2))\n}\nmul() {\n\tx=$(($1 * $2))\n\techo $x\n}\nsub() {\n\techo $(($1 - $2))\n}\n"

	addNamed   = "killed calc.toy 2 \techo $(($1 + $2))\ncaught calc.toy 2 test_a\n"
	addUnnamed = "killed calc.toy 2 \techo $(($1 + $2))\n"
	addUnbuilt = "killed calc.toy 2 \techo $(($1 + $2))\nunbuilt calc.toy 2 \techo $(($1 + $2))\n"
	mulBoth    = "killed calc.toy 5 \tx=$(($1 * $2))\nsurvived calc.toy 6 \techo $x\n"
	subCaught  = "killed calc.toy 9 \techo $(($1 - $2))\ncaught calc.toy 9 test_b\n"
)

// answerPass is one mapped pass one of add, mul and sub: tests are the ids
// of the tests each function's run chooses, none for one that has no id.
// Its run gives report; with problem, only as the helper's report before
// the reruns alone.
type answerPass struct {
	tests           map[string]map[string]string
	report, problem string
}

// answerRuns are the functions each of passes ran, in order on one store,
// and the "detection map" lines they logged.
func answerRuns(t *testing.T, passes ...answerPass) (runs [][]string, lines []mapLine) {
	t.Helper()
	root := fixture.Committed(t, map[string]string{"calc.toy": answerCalc, "calc_test.toy": ". ./calc.toy\ntest_a() {\n\t:\n}\n"})
	l := typeChecked{}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics")
	for _, p := range passes {
		var ran []string
		r := mappedRun{
			argv: func(f string) []string { return []string{"run", f} },
			tests: func(funcs []string) (map[string]string, bool) { // of several functions: the tests of each
				all := map[string]string{}
				for _, f := range funcs {
					ids, ok := p.tests[f]
					if !ok {
						return nil, false
					}
					maps.Copy(all, ids)
				}
				return all, true
			},
			survivors: l.ParseSurvivors,
			set: func(known func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
				ran = slices.Clone(funcs)
				if p.problem != "" {
					known([]byte(p.report))
					return nil, p.problem
				}
				set := map[lang.Mutant]bool{}
				ms, _ := parse([]byte(p.report))
				for _, m := range ms {
					set[m] = true
				}
				return set, ""
			},
		}
		oc := (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c)
		_, problem := mappedPackageOf(l, c, oc, root, ".", []string{"add", "mul", "sub"}, "", map[string]string{}, map[string]string{}, func(lang.Mutant) bool { return true }, r)
		if problem != p.problem {
			t.Fatalf("problem %q, want %q", problem, p.problem)
		}
		runs = append(runs, ran)
	}
	return runs, mapLines(t, c.Metrics)
}

// mapLine is a "detection map" line of the metrics file.
type mapLine struct {
	Package              string
	Kept, Again, Unnamed int
}

func mapLines(t *testing.T, path string) []mapLine {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var lines []mapLine
	for d := json.NewDecoder(f); d.More(); {
		var rec struct {
			Msg string
			mapLine
		}
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "detection map" {
			lines = append(lines, rec.mapLine)
		}
	}
	return lines
}

// everyFunc gives each function's run the same tests.
func everyFunc(ids map[string]string) map[string]map[string]string {
	return map[string]map[string]string{"add": ids, "mul": ids, "sub": ids}
}

// A mutant that does not compile needs no test (#2133): its answer holds
// under any edit of a test, that of a mutant without a name does not.
func TestAnswerOfAMutantThatDoesNotCompileHolds(t *testing.T) {
	was, is := everyFunc(map[string]string{"test_a": "1", "test_b": "1"}), everyFunc(map[string]string{"test_b": "1"})
	for _, tc := range []struct {
		name, add string
		want      []string
	}{
		{"does not compile", addUnbuilt, nil},
		{"no name", addUnnamed, []string{"add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runs, _ := answerRuns(t, answerPass{tests: was, report: tc.add + subCaught}, answerPass{tests: is, report: tc.add})
			if !slices.Equal(runs[1], tc.want) {
				t.Errorf("second run of %v, want %v", runs[1], tc.want)
			}
		})
	}
}

// The answers stored before the reruns alone (#2141) hold the names and the
// tests too (#2133), and a cut run stores them (#1605).
func TestAnswerBeforeTheRerunsAloneHoldsTheNames(t *testing.T) {
	was, is := everyFunc(map[string]string{"test_a": "1", "test_b": "1"}), everyFunc(map[string]string{"test_a": "2", "test_b": "1"})
	report := addNamed + mulBoth + subCaught
	runs, _ := answerRuns(t, answerPass{tests: was, report: report, problem: "cut off"}, answerPass{tests: is, report: addNamed + mulBoth})
	if want := []string{"add", "mul"}; !slices.Equal(runs[1], want) {
		t.Errorf("second run of %v, want %v", runs[1], want)
	}
}

// A test caught a mutant under a name that is none of the function's chosen
// tests: its id is unknown, so the answer never holds (#2133).
func TestAnswerNamedByATestThatWasNotChosenDoesNotHold(t *testing.T) {
	ids := everyFunc(map[string]string{"test_b": "1"})
	runs, _ := answerRuns(t, answerPass{tests: ids, report: addNamed + subCaught}, answerPass{tests: everyFunc(map[string]string{"test_a": "1", "test_b": "1"}), report: addNamed})
	if want := []string{"add"}; !slices.Equal(runs[1], want) {
		t.Errorf("second run of %v, want %v", runs[1], want)
	}
}

// One run answers all missed functions, with the tests chosen for all of
// them. A mutant of add that no named test caught may be caught by a test
// that only sub chose, so add stores no answer then (#2133): test_b changed,
// or without an id, runs it again. Any other answer of add holds.
func TestUnnamedCatchOfAWiderRunIsNotStored(t *testing.T) {
	a := map[string]string{"test_a": "1"}
	chosen := func(sub map[string]string) map[string]map[string]string {
		p := map[string]map[string]string{"add": a, "mul": a}
		if sub != nil {
			p["sub"] = sub
		}
		return p
	}
	was, is := chosen(map[string]string{"test_a": "1", "test_b": "1"}), chosen(map[string]string{"test_a": "1", "test_b": "2"})
	for _, tc := range []struct {
		name, add     string
		first, second map[string]map[string]string
		want          []string
	}{
		{"no name", addUnnamed, was, is, []string{"add", "sub"}},
		{"no name, a test without an id", addUnnamed, chosen(nil), chosen(nil), []string{"add", "sub"}},
		{"a name", addNamed, was, is, []string{"sub"}},
		{"not caught", "survived calc.toy 2 \techo $(($1 + $2))\n", was, is, []string{"sub"}},
		{"does not compile", addUnbuilt, was, is, []string{"sub"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runs, _ := answerRuns(t, answerPass{tests: tc.first, report: tc.add + subCaught}, answerPass{tests: tc.second, report: tc.add + subCaught})
			if !slices.Equal(runs[1], tc.want) {
				t.Errorf("second run of %v, want %v", runs[1], tc.want)
			}
		})
	}
}

// A function with a chosen test without an id stores nothing; the others
// beside it do (#2133).
func TestAnswerWithoutAnIDIsNotStored(t *testing.T) {
	ids := map[string]string{"test_a": "1", "test_b": "1"}
	report := addNamed + mulBoth + subCaught
	runs, _ := answerRuns(t, answerPass{tests: map[string]map[string]string{"add": ids, "sub": ids}, report: report}, answerPass{tests: everyFunc(ids), report: mulBoth})
	if want := []string{"mul"}; !slices.Equal(runs[1], want) {
		t.Errorf("second run of %v, want %v", runs[1], want)
	}
}

// The metrics say for each package how many mutants kept their answer, how
// many with an answer run again, and how many caught ones have no name
// (#2133).
func TestDetectionMapLine(t *testing.T) {
	was, is := everyFunc(map[string]string{"test_a": "1", "test_b": "1"}), everyFunc(map[string]string{"test_a": "2", "test_b": "1"})
	for _, tc := range []struct {
		name          string
		first, second string // the reports
		want          []mapLine
	}{
		{"names", addNamed + mulBoth + subCaught, addNamed + mulBoth, []mapLine{{".", 0, 0, 1}, {".", 1, 3, 1}}},
		{"does not compile", addUnbuilt + mulBoth + subCaught, mulBoth, []mapLine{{".", 0, 0, 1}, {".", 2, 2, 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := answerRuns(t, answerPass{tests: was, report: tc.first}, answerPass{tests: is, report: tc.second}); !slices.Equal(got, tc.want) {
				t.Errorf("detection map lines %v, want %v", got, tc.want)
			}
		})
	}
}

// Of the mutants with a kept answer only the caught one without a name counts
// as unnamed (#2133): not one that does not compile, nor one no test caught.
func TestDetectionMapLineOfKeptAnswers(t *testing.T) {
	p := answerPass{tests: everyFunc(map[string]string{"test_a": "1", "test_b": "1"}), report: addUnbuilt + mulBoth + subCaught}
	if _, got := answerRuns(t, p, p); !slices.Equal(got, []mapLine{{".", 0, 0, 1}, {".", 4, 0, 1}}) {
		t.Errorf("detection map lines %v, want 4 kept and 1 unnamed in the second", got)
	}
}

// An adapter that names no test logs no such line (#2133).
func TestNoDetectionMapLineWithoutNames(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": answerCalc})
	l := typeChecked{}
	c := runner.LoadConfig()
	c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics")
	r := mappedRun{
		argv:      func(f string) []string { return []string{"run", f} },
		survivors: l.ParseSurvivors,
		set: func(func([]byte), func([]byte) ([]lang.Mutant, error), []string) (map[lang.Mutant]bool, string) {
			return nil, ""
		},
	}
	mappedPackageOf(l, c, (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c), root, ".", []string{"add"}, "ids", map[string]string{}, map[string]string{}, func(lang.Mutant) bool { return true }, r)
	if got := mapLines(t, c.Metrics); len(got) != 0 {
		t.Errorf("detection map lines %v, want none", got)
	}
}
