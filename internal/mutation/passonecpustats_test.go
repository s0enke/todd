package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// logPassOneStats tells in the PassOneStatsRead event how many mutants their
// CPU limit ended (#1047).
func TestLogPassOneStatsCPU(t *testing.T) {
	po := statsReporting{stats: lang.PassOneStats{CPULimited: 2}}
	var heard domaineventtest.Memory
	var c runner.Config
	c.Events = &heard

	logPassOneStats(po, nil, c, "calc", 1)

	got := eventsOf[domainevent.PassOneStatsRead](&heard)
	if len(got) != 1 || got[0].CPULimited != 2 {
		t.Errorf("PassOneStatsRead events = %+v; want one with CPULimited 2", got)
	}
}
