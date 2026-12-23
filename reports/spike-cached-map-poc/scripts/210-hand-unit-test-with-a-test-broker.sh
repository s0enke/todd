export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/added/ofbroker_test.go <<'GO'
package added

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// oneMaps is a test broker (Cockburn's repository broker, set by the test
// case): it answers every run with the same maps port and keeps the
// languages it was asked for.
type oneMaps struct {
	maps  testrun.Maps
	asked *[]lang.Language
}

func (b oneMaps) For(l lang.Language, _ runner.Config) testrun.Maps {
	*b.asked = append(*b.asked, l)
	return b.maps
}

// The core asks its broker which maps a run asks, and the broker's in-memory
// adapter answers: no tool runs, and the map's problem is Of's.
func TestOfAsksItsBrokerForTheMaps(t *testing.T) {
	maps := &testruntest.Maps{A: testrun.MapA{Problem: "no map"}}
	var asked []lang.Language
	content := "test_add() {\n\ttrue\n}\n"

	ms, problem := Of(oneMaps{maps, &asked}, &testruntest.KeptMaps{}, vcstest.Memory{T: t}, toy.Toy{}, runner.Config{}, t.TempDir(), "calc_test.toy", content)

	if ms != nil || problem != "no map" {
		t.Errorf("Of = %v, %q, want no mutant and the map's problem", ms, problem)
	}
	if len(asked) != 1 || asked[0] != (toy.Toy{}) {
		t.Errorf("broker asked for %v, want once for toy", asked)
	}
	if len(maps.Asked) != 1 || maps.Asked[0].Files["calc_test.toy"] != content {
		t.Errorf("maps asked %+v, want once for the tree after the edit", maps.Asked)
	}
}
GO
