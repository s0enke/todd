package refactor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit to more than its tests mutates the whole package, through
// the selection, which logs why (#1330): no plain run without a reason.
func TestOfTestEditOfMoreThanTestsLogsTheWholePackage(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	k := toyScripted{named: toyGreen, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}
	base.Of(git.Adapter{}, k, root) // todd's first check saw the commit: T0 (#560)
	conf := headConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, conf, root, "calc_test.toy", toySeeded, judge.State{Result: lang.Green}, nil)

	b, _ := os.ReadFile(conf.Metrics)
	var wholes []string
	for line := range strings.Lines(string(b)) {
		var rec struct{ Msg, Whole string }
		if json.Unmarshal([]byte(line), &rec) == nil && rec.Msg == "selection" {
			wholes = append(wholes, rec.Whole)
		}
	}
	if !slices.Contains(wholes, "every function") {
		t.Errorf("verdict %v, selection lines' whole %q; want every function", v, wholes)
	}
}
