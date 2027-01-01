package runner

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// Outcomes wires the store of the check over the real run (#1595): the first
// check of a tree runs the units, the second one takes that run. Another root
// takes nothing (#1295). The lines show the command with its real limit.
func TestOutcomesTakesTheRunOfAnEarlierCheck(t *testing.T) {
	files := map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"}
	root, other := fixture.Committed(t, files), fixture.Committed(t, files)
	l, cache := wholeKeyed{}, t.TempDir()
	line := func(msg, store string) map[string]any {
		rec := map[string]any{"msg": msg, "argv": []any{"sh", "-c", "echo pass test_p", "every", "1m0s"}}
		if store != "" {
			rec["store"] = store
		}
		return rec
	}
	for _, check := range []struct {
		name, in string
		stored   bool
		lines    []map[string]any
	}{
		{"the first check", root, false, []map[string]any{line("store miss", "units run")}},
		{"the second check", root, true, []map[string]any{line("stored run", "")}},
		{"another root", other, false, nil},
	} {
		c := ConfigFrom(nil)
		c.Cache, c.TestTimeout, c.Metrics = cache, time.Minute, filepath.Join(t.TempDir(), "metrics.jsonl")
		c.Outcomes = &OutcomeCache{Lang: l, Root: root}

		a := Outcomes(git.Adapter{}, l, c).Outcome(testrun.OutcomeQ{Root: check.in, Units: []lang.Unit{{Package: ".", Test: "test_p"}}})

		if want := (testrun.OutcomeA{Result: lang.Green, Units: map[lang.UnitID]bool{{".", "test_p"}: true}, Stored: check.stored}); !reflect.DeepEqual(a, want) {
			t.Errorf("%s: got %+v; want %+v", check.name, a, want)
		}
		var lines []map[string]any
		for _, rec := range toytest.Records(t, c.Metrics) {
			if rec["store"] != "units run" && rec["msg"] != "stored run" {
				continue // such as the lines of the stored tests of the run
			}
			got := map[string]any{"msg": rec["msg"], "argv": rec["argv"]}
			if rec["store"] != nil {
				got["store"] = rec["store"]
			}
			lines = append(lines, got)
		}
		if !reflect.DeepEqual(lines, check.lines) {
			t.Errorf("%s: lines %v; want %v", check.name, lines, check.lines)
		}
	}
}
