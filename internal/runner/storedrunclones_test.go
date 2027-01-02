package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// The event of a stored run says whether the clone or another one stored it
// (#2084).
func TestAStoredRunSaysWhoseItIs(t *testing.T) {
	files := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"}
	asking, other := fixture.Committed(t, files), fixture.Committed(t, files)
	l, units := toytest.AskedUnits{}, []lang.Unit{{Package: ".", Test: "a"}}
	for _, tc := range []struct{ name, storedIn, want string }{
		{"its own", asking, "1 <nil>"},
		{"another clone's", other, "<nil> 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := t.TempDir()
			config := func(root string) Config {
				c := WithRoot(ConfigFrom([]string{"TODD_CACHE=" + cache}), root)
				c.Project = "one:"
				c.Outcomes = &OutcomeCache{Lang: l, Root: root}
				return c
			}
			stored := config(tc.storedIn)
			command := func(limit func([]lang.Unit) time.Duration) []string { return UnitsCommand(l, stored, limit, units) }
			stored.Outcomes.Start(git.Adapter{}, stored).Put(nil, command, outcomes.Outcome{Result: lang.Green})
			var heard domaineventtest.Memory
			c := config(asking)
			c.Events = &heard

			Outcomes(git.Adapter{}, l, c).Stored(testrun.OutcomeQ{Root: asking, Units: units})

			var got []string
			for _, e := range eventsOf[domainevent.StoredRunTaken](&heard) {
				got = append(got, cloneCounts(e.Clone))
			}
			if want := []string{tc.want}; !slices.Equal(got, want) {
				t.Errorf("counted %q, want %q", got, want)
			}
		})
	}
}
