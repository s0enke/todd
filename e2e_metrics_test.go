package todd_test

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// A check through the binary writes its lines to the file that TODD_METRICS
// names: each line has the id of the check, and the line of the check has the
// fields that the readers of the log depend on (#75, #1888).
func TestCheckThroughTheBinaryWritesTheMetricsFile(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      toyAdd,
		"calc_test.toy": toyAddTest(`[ "$(add 2 3)" = 5 ]`),
	})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")

	todd(t, dir, toyAdd+"# a comment\n", []string{"TODD_METRICS=" + metrics, "TODD_TEST_TIMEOUT=60s"}, "check", dir, "calc.toy")

	recs := toytest.Records(t, metrics)
	names := map[string]map[string]any{}
	for _, r := range recs {
		if id, _ := r["check_id"].(string); id == "" || id != recs[0]["check_id"] {
			t.Errorf("line %v, want the check id of the first line %v", r, recs[0])
		}
		names[r["msg"].(string)] = r
	}
	if names["check start"] == nil || names["tool run"] == nil {
		t.Errorf("lines %v, want a check start and a tool run", recs)
	}
	want := []string{"bindings_loads", "bindings_ms", "cause", "check_id", "file", "level", "ms", "msg", "mutants_off", "time", "verdict"}
	if got := slices.Sorted(maps.Keys(names["check"])); !slices.Equal(got, want) || names["check"]["file"] != "calc.toy" {
		t.Errorf("check line %v, want one of calc.toy with the fields %v", names["check"], want)
	}
}
