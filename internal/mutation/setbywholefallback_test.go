package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// setByWholeFallbacks are the PassOneFellBackWhole events of a SetBy whose
// helper has the stats (#1362).
func setByWholeFallbacks(t *testing.T, stats lang.PassOneStats) []domainevent.PassOneFellBackWhole {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, stats}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	var heard domaineventtest.Memory
	c.Events = &heard

	if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}
	return eventsOf[domainevent.PassOneFellBackWhole](&heard)
}

// TestSetPassOneLogsWholeFallbackOutput through SetBy (#1362): a whole
// fallback emits a PassOneFellBackWhole event with the head of the failed
// one build's output (#1266).
func TestSetByPassOneLogsWholeFallbackOutput(t *testing.T) {
	events := setByWholeFallbacks(t, lang.PassOneStats{WholeFallback: true, WholeFallbackOutput: []string{"# example.com/calc", "sw_calc.go:3:2: undefined: x"}})

	if len(events) != 1 || events[0].Package != "." || events[0].Output != "# example.com/calc\nsw_calc.go:3:2: undefined: x" {
		t.Errorf("PassOneFellBackWhole events = %+v; want one for package . with the build's output", events)
	}
}

// TestSetPassOneNoWholeFallbackLine through SetBy (#1362): a one build that
// compiled emits no PassOneFellBackWhole event (#1266).
func TestSetByPassOneNoWholeFallbackLine(t *testing.T) {
	if events := setByWholeFallbacks(t, lang.PassOneStats{}); len(events) != 0 {
		t.Errorf("PassOneFellBackWhole events = %+v; want none", events)
	}
}
