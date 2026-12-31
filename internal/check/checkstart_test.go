package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// startProbe is toy that notes, each time the check asks it for a tool's
// argv, whether the metrics file already holds the check's start.
type startProbe struct {
	toy.Toy
	metrics string
	seen    *[]bool
}

func (p startProbe) asked() {
	b, _ := os.ReadFile(p.metrics)
	*p.seen = append(*p.seen, strings.Contains(string(b), `"msg":"check start"`))
}

func (p startProbe) TestCommand(limit time.Duration) []string {
	p.asked()
	return p.Toy.TestCommand(limit)
}

func (p startProbe) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	p.asked()
	return p.Toy.Units(limit, only)
}

func (p startProbe) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	p.asked()
	return p.Toy.UnitsCommand(limit, units)
}

func (p startProbe) NamedTestsCommand(limit time.Duration, tests []string) []string {
	p.asked()
	return p.Toy.NamedTestsCommand(limit, tests)
}

func (p startProbe) Mutation(dir string, funcs []string) ([]string, string) {
	p.asked()
	return p.Toy.Mutation(dir, funcs)
}

func (p startProbe) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	p.asked()
	return p.Toy.TestsMutation(dir, funcs, tests, limit)
}

func (p startProbe) DepsCommand() []string {
	p.asked()
	return p.Toy.DepsCommand()
}

// A check logs its start, with its file and root, before it asks for any
// tool's argv (#891): while the first tool runs, a reader of the metrics
// knows which file is under check, and joins the later lines by check_id.
func TestCheckLogsStartBeforeAnyRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	var seen []bool

	Check(runwire.Broker, runwire.Kept, git.Adapter{}, startProbe{metrics: conf.Metrics, seen: &seen}, conf, root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if len(seen) == 0 || slices.Contains(seen, false) {
		t.Errorf("asked for argv %d times, start logged before each: %v; want it before the first", len(seen), seen)
	}
	type record struct {
		Msg, File, Root string
		CheckID         string `json:"check_id"`
	}
	var start, end record
	data, err := os.ReadFile(conf.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(data)) {
		var r record
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatal(err)
		}
		switch r.Msg {
		case "check start":
			start = r
		case "check":
			end = r
		}
	}
	if start.File != "calc.toy" || start.Root != root || start.CheckID == "" || start.CheckID != end.CheckID {
		t.Errorf("start %+v, check %+v; want calc.toy, %s, the check's check_id", start, end, root)
	}
}
