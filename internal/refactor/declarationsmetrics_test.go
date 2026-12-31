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

// The declaration check logs one declarations line (#1350): its mutants,
// how many pass one settled, how many ran their covering units after it,
// and how long the step took.
func TestDeclarationsMetricsLine(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(check string) string {
		return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\n\ntest_limit() {\n\t[ \"$LIMIT\" = 10 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "LIMIT=10\n\nadd() {\n\techo $(($1 + $2 + LIMIT - 10))\n}\n\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": test(`[ "$(add 2 3)" = 5 ]`),
	})
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	c.PassOne = true
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	answered := 0
	var named []string
	l := declaredPassOne{declared: declared{answered: &answered, named: &named}, report: `killed calc.toy 1 LIMIT=10\n`}

	OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "calc_test.toy", test(`[ -n "$(add 2 3)" ]`), judge.State{Result: lang.Green}, nil)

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
	if len(got) != 1 || got[0]["mutants"] != 1.0 || got[0]["settled"] != 1.0 || got[0]["runs"] != 0.0 || got[0]["ms"] == nil {
		t.Errorf("declarations lines %v; want one: 1 mutant, 1 settled, 0 runs, its ms", got)
	}
}
