export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo && cat > internal/refactor/passingnow_test.go <<'GO'
package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runport/fake"
)

// The core asks the port, not an adapter: an in-memory adapter answers
// here, and no tool runs.
func TestPassingNowKeepsOnlyThePassingUnits(t *testing.T) {
	green, red := lang.Unit{Name: "TestGreen"}, lang.Unit{Name: "TestRed", Failed: true}
	maps := &fake.Maps{A: runport.MapA{Map: lang.CoverageMap{Units: []lang.Unit{green, red}}}}

	now := passingNow(maps, "/root", map[string]string{"a.go": "package a"})

	if len(now.Units) != 1 || now.Units[0].Name != "TestGreen" {
		t.Errorf("units = %v, want only TestGreen", now.Units)
	}
	if len(maps.Asked) != 1 || maps.Asked[0].Root != "/root" || maps.Asked[0].Files["a.go"] != "package a" {
		t.Errorf("asked = %+v, want once for the tree after", maps.Asked)
	}
	if q := maps.Asked[0]; q.Only != nil || q.Also != nil || q.All {
		t.Errorf("asked = %+v, want the map of every unit", q)
	}
}

func TestPassingNowWithoutAMapHasNoUnit(t *testing.T) {
	maps := &fake.Maps{A: runport.MapA{Problem: "no map"}}

	if now := passingNow(maps, "/root", nil); len(now.Units) != 0 {
		t.Errorf("units = %v, want none", now.Units)
	}
}
GO
