package golang

import (
	"reflect"
	"testing"
)

// PassOneStats reads the helper's vet findings by analyzer (#1276), so todd
// logs which analyzers drove the vet fallbacks.
func TestPassOneStatsVetFindings(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"vetFindings":{"composites":3},"killed":[]}`))
	if want := map[string]int{"composites": 3}; !reflect.DeepEqual(got.VetFindings, want) {
		t.Errorf("got %v, want %v", got.VetFindings, want)
	}
}
