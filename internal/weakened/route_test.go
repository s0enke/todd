package weakened

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// The judging of a test edit that leaves the tests red names itself in its
// tool runs (#1463).
func TestOfLogsItsRoute(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, log := toyProject(t)
	k := toyCanned{
		before: toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6))),
		after:  toyCoverage(toyUnit("test_sub", false, toyLines(1, 6))),
		list:   toyListed(toyAdd, toySub),
		catch:  map[string]string{"test_add": toyAddLine},
		log:    log,
	}
	var heard domaineventtest.Memory
	c := config()
	c.Events, c.Metrics = &heard, "" // to no file that TODD_METRICS names

	Of(k, c, root, "calc_test.toy", toyNoAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_sub"}: true}})

	runs := 0
	for _, h := range heard.Heard() {
		if _, ok := h.Event.(domainevent.ToolRan); !ok {
			continue
		}
		runs++
		if h.Of.Route != "weakened" {
			t.Errorf("a tool run has route %q, want weakened", h.Of.Route)
		}
	}
	if runs == 0 {
		t.Errorf("heard %v, want a tool run", heard.Events())
	}
}
