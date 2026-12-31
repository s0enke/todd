package runner

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/outcomes"
)

// The line of a stored run says whether the clone or another one stored it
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
			stored.Outcomes.Start(git.Adapter{}, stored).Put(nil, UnitsOutcomeCommand(l, stored, units), outcomes.Outcome{Result: lang.Green})
			c := config(asking)
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			StoredUnits(git.Adapter{}, l, c, nil, units)

			var got []string
			for _, rec := range toytest.Records(t, c.Metrics) {
				if rec["msg"] == "stored run" {
					got = append(got, fmt.Sprint(rec["own_clone"], rec["other_clone"]))
				}
			}
			if want := []string{tc.want}; !slices.Equal(got, want) {
				t.Errorf("counted %q, want %q", got, want)
			}
		})
	}
}
