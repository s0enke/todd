package runner

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// Each line of a judging that took a route carries its name, so the runs of
// a check that ends at the deadline say which judging they were for
// (#1463); without one a line has none.
func TestLogLineCarriesTheRoute(t *testing.T) {
	for name, c := range map[string]struct {
		route string
		want  any
	}{
		"on a route": {"weakened", "weakened"},
		"on none":    {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log.jsonl")

			Exec{Log: log, Route: c.route}.LogLine("pass 1 run")

			if recs := toytest.Records(t, log); len(recs) != 1 || recs[0]["route"] != c.want {
				t.Errorf("log %v, want one line with route %v", recs, c.want)
			}
		})
	}
}
