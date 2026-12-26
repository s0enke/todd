package weakened

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// The judging of a test edit that leaves the tests red names itself in the
// lines of its tool runs (#1463).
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
	c := config()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	Of(k, c, root, "calc_test.toy", toyNoAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_sub"}: true}})

	b, err := os.ReadFile(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	runs := 0
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec struct{ Msg, Route string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg != "tool run" {
			continue
		}
		runs++
		if rec.Route != "weakened" {
			t.Errorf("a tool run line has route %q, want weakened", rec.Route)
		}
	}
	if runs == 0 {
		t.Errorf("no tool run line in %s", b)
	}
}
