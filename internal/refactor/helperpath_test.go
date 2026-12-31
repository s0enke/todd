package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// toyHelped is toy with a pass-one helper.
type toyHelped struct{ toy.Toy }

func (k toyHelped) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := k.Toy.ParseUnits(stdout)
	for i := range m.Units {
		m.Units[i].CPU = time.Second // todd starts the helper only with CPU times
	}
	return m, err
}

func (toyHelped) PassOneFor(run lang.PassOneRun) lang.Language { return toyHelpedRun{run: run} }

func (toyHelped) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (toyHelped) PassOneFingerprint() string { return "helped" }

// toyHelpedRun is the helper's run: toy's own mutation run of the tests that
// todd gave the run or its mutants.
type toyHelpedRun struct {
	toy.Toy
	run lang.PassOneRun
}

func (r toyHelpedRun) Mutation(dir string, funcs []string) ([]string, string) {
	tests := slices.Clone(r.run.Tests)
	for _, m := range r.run.Mutants {
		tests = append(tests, m.Tests...)
	}
	return r.TestsMutation(dir, funcs, tests, 0)
}

const (
	helpedCalc = sinceCalc + "neg() {\n\techo $((0 - $1))\n}\n"
	helpedAdd  = "[ \"$(add 2 3)\" = 5 ]"
	helpedSub  = "[ \"$(sub 3 2)\" = 1 ]"
	helpedNeg  = "[ \"$(neg 4)\" = -4 ]"
)

// helpedTests is a test file of calc.toy with tests, each a name and a body.
func helpedTests(tests ...[2]string) string {
	src := ". ./calc.toy\n"
	for _, test := range tests {
		src += test[0] + "() {\n\t" + test[1] + "\n}\n"
	}
	return src
}

// helpedLines are the lines named msg in the metrics file at path.
func helpedLines(t *testing.T, path, msg string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var lines []map[string]any
	for d := json.NewDecoder(f); d.More(); {
		var line map[string]any
		if err := d.Decode(&line); err != nil {
			t.Fatal(err)
		}
		if line["msg"] == msg {
			lines = append(lines, line)
		}
	}
	return lines
}

// wantHelped checks that pass one ran, and each run by the helper, with no
// reason against it.
func wantHelped(t *testing.T, metrics string) {
	t.Helper()
	runs := helpedLines(t, metrics, "pass 1 run")
	if len(runs) == 0 {
		t.Error("no pass 1 run")
	}
	for _, r := range runs {
		if r["path"] != "helper" || r["preamble why"] != nil {
			t.Errorf("pass 1 run %v; want the helper's, with no reason", r)
		}
	}
}

// Pass one of a test edit runs the tests of the tree after the edit (#2127).
// So the helper can run it also when the edit moves a check into another test,
// or deletes or renames a test.
func TestOfRunsTheHelperOnTheTreeAfterTheEdit(t *testing.T) {
	ops, neg := [2]string{"test_ops", helpedAdd + " && " + helpedSub}, [2]string{"test_neg", helpedNeg}
	for name, tc := range map[string]struct{ old, edit, verdict, cause string }{
		"a check moves into another test": {
			helpedTests(ops, neg),
			helpedTests([2]string{"test_ops", helpedAdd}, [2]string{"test_neg", helpedNeg + " && " + helpedSub}),
			"allow", "refactor",
		},
		"a check is dropped": {
			helpedTests(ops, neg),
			helpedTests([2]string{"test_ops", helpedAdd}, neg),
			"deny", "test-weakened",
		},
		"a test is deleted": {
			helpedTests(ops, [2]string{"test_sub", helpedSub}, neg),
			helpedTests(ops, neg),
			"allow", "refactor",
		},
		"a test is renamed": {
			helpedTests(ops, neg),
			helpedTests([2]string{"test_add_and_sub", ops[1]}, neg),
			"allow", "refactor",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": helpedCalc, "calc_test.toy": tc.old})
			c := headConfig()
			c.PassOne, c.Metrics = true, filepath.Join(t.TempDir(), "metrics.jsonl")

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, toyHelped{}, c, root, "calc_test.toy", tc.edit, judge.State{Result: lang.Green}, nil)

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
			wantHelped(t, c.Metrics)
		})
	}
}

// The end of a removal runs against the last green, whose map has the test
// that the edit deletes. Its run names only tests of its own tree (#2128), so
// the helper can run it.
func TestOfRunsTheHelperAtTheEndOfARemoval(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	add := [2]string{"test_add", helpedAdd}
	unit := func(test string, lines ...int) lang.Unit {
		u := lang.Unit{Package: ".", Test: test}
		for _, n := range lines {
			u.Ran = append(u.Ran, lang.Block{File: "calc.toy", From: n, To: n})
		}
		return u
	}
	for name, tc := range map[string]struct {
		deleted        [2]string
		ran            int // the line that the deleted test ran
		verdict, cause string
	}{
		"another test runs the function": {[2]string{"test_again", helpedAdd}, 2, "allow", "refactor"},
		"the only test of the function":  {[2]string{"test_sub", helpedSub}, 5, "deny", "test-weakened"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": sinceCalc, "calc_test.toy": helpedTests(add, tc.deleted)}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range files {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			if err := runwire.Kept.SaveHead(root, covermap.Taken{
				Tree: covermap.Tree{Files: record.Files},
				Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
					unit("test_add", 2), unit(tc.deleted[0], tc.ran),
				}},
			}); err != nil {
				t.Fatal(err)
			}
			c := headConfig()
			c.PassOne, c.Metrics = true, filepath.Join(t.TempDir(), "metrics.jsonl")
			after := judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, toyHelped{}, c, root, "calc_test.toy", helpedTests(add), after, nil)

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
			wantHelped(t, c.Metrics)
		})
	}
}
