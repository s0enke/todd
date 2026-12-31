package refactor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// storedDeclared is declared with a fingerprint, so the outcome store keeps
// its runs (Q88).
type storedDeclared struct{ declared }

func (storedDeclared) Fingerprint() []string { return []string{"echo", "toy"} }

// The declarations line counts a mutant whose run's outcome the store had
// apart from the runs (#1739): runs are the mutants that ran. The second
// check of the same edit on one store takes the first check's run.
func TestDeclarationsMetricsLineStored(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	test := func(check string) string {
		return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\n\ntest_limit() {\n\t[ \"$LIMIT\" = 10 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "LIMIT=10\n\nadd() {\n\techo $(($1 + $2 + LIMIT - 10))\n}\n\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": test(`[ "$(add 2 3)" = 5 ]`),
	})
	c := runner.LoadConfig()
	c.TestTimeout, c.Base, c.PassOne, c.Cache = 10*time.Second, "HEAD", false, t.TempDir()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	answered := 0
	var named []string
	l := storedDeclared{declared{answered: &answered, named: &named}}
	check := func() {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "calc_test.toy", test(`[ -n "$(add 2 3)" ]`), judge.State{Result: lang.Green}, nil)
	}
	check()

	check()

	b, _ := os.ReadFile(c.Metrics)
	var got []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec map[string]any
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec["msg"] == "declarations" {
			got = append(got, rec)
		}
	}
	if len(got) != 2 || got[1]["mutants"] != 1.0 || got[1]["settled"] != 0.0 || got[1]["stored"] != 1.0 || got[1]["runs"] != 0.0 {
		t.Errorf("declarations lines %v; want two, the second: 1 mutant, 0 settled, 1 stored, 0 runs", got)
	}
}
