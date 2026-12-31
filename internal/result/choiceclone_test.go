package result

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// provenBy is a store whose nearest proven maps are of this clone.
type provenBy struct {
	testrun.KeptMaps
	clone savedby.Clone
}

func (k provenBy) NearestProven(root string, now covermap.Tree) []covermap.Taken {
	proven := k.KeptMaps.NearestProven(root, now)
	for i := range proven {
		proven[i].SavedBy = k.clone
	}
	return proven
}

// The line of the affected choice says whether the clone or another one saved
// the picked map. The map of the last green is always its own. Without a map,
// or if it is not known whose the map is, the line says nothing (#2084).
func TestTheChoiceLineSaysWhoseThePickedMapIs(t *testing.T) {
	green := &built{name: "green", calc: toyCalc, toolchain: "ours", ran: 4}
	for _, tc := range []struct {
		name   string
		green  *built
		proven []built
		clone  savedby.Clone // of the proven map
		want   string        // picked, clone
	}{
		{"the last green", green, nil, savedby.Unknown, "last-green own"},
		{"no last green", nil, nil, savedby.Unknown, "last-green <nil>"},
		{"its own proven map", green, []built{{name: "a", calc: toySwap, toolchain: "ours"}}, savedby.Own, "proven own"},
		{"a proven map of another clone", green, []built{{name: "a", calc: toySwap, toolchain: "ours"}}, savedby.Other, "proven other"},
		{"a proven map of no known clone", green, []built{{name: "a", calc: toySwap, toolchain: "ours"}}, savedby.Unknown, "proven <nil>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			root, log := toyProject(t)
			saveMaps(t, root, tc.green, tc.proven)
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")

			ch, problem := choose(provenBy{runwire.Kept, tc.clone}, git.Adapter{}, pinned{toolchain: "ours", log: log}, conf, root, map[string]string{"calc.toy": toySwap})
			defer func() { _ = os.RemoveAll(ch.dir) }()

			if problem != "" {
				t.Fatal(problem)
			}
			got := ""
			for _, rec := range toytest.Records(t, conf.Metrics) {
				if rec["msg"] == "affected choice" {
					got += fmt.Sprint(rec["picked"], " ", rec["clone"])
				}
			}
			if got != tc.want {
				t.Errorf("logged %q, want %q", got, tc.want)
			}
		})
	}
}
