package runner

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// Each line of a check carries its check's id, so a line joins to the
// check's own line (#802); outside a check a line has none.
func TestLogLineCarriesTheCheckID(t *testing.T) {
	for name, c := range map[string]struct {
		id   string
		want any
	}{
		"in a check":      {"c1", "c1"},
		"outside a check": {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log.jsonl")

			Exec{Log: log, CheckID: c.id}.LogLine("tool run")

			if recs := toytest.Records(t, log); len(recs) != 1 || recs[0]["check_id"] != c.want {
				t.Errorf("log %v, want one line with check_id %v", recs, c.want)
			}
		})
	}
}
