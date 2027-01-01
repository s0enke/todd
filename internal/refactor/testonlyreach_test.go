package refactor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// readsKnown is toy with test ids and a fingerprint, so its answers are
// kept, whose units read no file.
type readsKnown struct{ toy.Toy }

func (readsKnown) Fingerprint() []string { return []string{"echo", "reads known"} }

func (readsKnown) TestIDs(pkg, _ []lang.Shape) map[string]string {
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

func (r readsKnown) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := r.Toy.ParseUnits(stdout)
	for i := range m.Units {
		m.Units[i].Read = &lang.Reads{}
	}
	return m, err
}

// ParseTestCalls gives no answer, so the answers have the reach's key (#2069).
func (readsKnown) ParseTestCalls([]string, []byte) (map[string]map[string]map[lang.Function]bool, error) {
	return nil, nil
}

// MutantReads says that the runs of each mutant read no file (#2068).
func (r readsKnown) MutantReads(report []byte) map[string]*lang.Reads {
	killed, _ := r.ParseMutation(report)
	survived, _ := r.ParseSurvivors(report)
	reads := map[string]*lang.Reads{}
	for _, m := range slices.Concat(killed, survived) {
		reads[m.ID] = &lang.Reads{}
	}
	return reads
}

// A test-only package's pass one keys the answers of a package on what its
// tests reach (#1391): a production change outside it keeps them.
func TestOfTestOnlyPackageKeepsAnswersOverAChangeOutsideTheReach(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e2e := func(call string) string {
		return ". ./calc/calc.toy\ntest_e2e() {\n\t[ \"$(" + call + ")\" = 5 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": ". ./calc/calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"e2e/e2e_test.toy":   e2e("add 2 3"),
		"other/other.toy":    "one() {\n\techo 1\n}\n",
	})
	c := headConfig()
	c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	edit := func() {
		c.Outcomes = &runner.OutcomeCache{Lang: readsKnown{}, Root: root}
		if v := TestRefactorCheck(runwire.Broker, git.Adapter{}, readsKnown{}, c, root, "e2e/e2e_test.toy", e2e("add 3 2")); v.Verdict != "allow" || v.Cause != "refactor" {
			t.Fatalf("got %s %q (%s), want allow refactor", v.Verdict, v.Cause, v.Reason)
		}
	}
	edit()
	if err := os.WriteFile(filepath.Join(root, "other/other.toy"), []byte("one() {\n\techo 2\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	edit()

	if lines := passOneLines(t, c.Metrics); !slices.Equal(lines, []string{"store miss reach", "store hit reach"}) {
		t.Errorf("lines %v, want a miss, then a hit, both of the reach's key", lines)
	}
}

// passOneLines are the message and key of each store line of map pass one
// in the metrics file at path, in order.
func passOneLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var lines []string
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Store, Key string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Store == "map pass one" {
			lines = append(lines, rec.Msg+" "+rec.Key)
		}
	}
	return lines
}
