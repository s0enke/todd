package judge

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// cutText is the end of a deny after an edit whose tests cut were stopped.
func cutText(cut string) string {
	return "; stopped at the limit, twice the time in the coverage map plus 10 s: " + cut + ": a test that hangs needs a fix, for one that only got slower try the edit again, its limit is longer then"
}

// The deny of a test edit names them too: an edited test keeps its limit from
// the map (#1458).
func TestTestEditDenyNamesTheTestCutAtItsLimit(t *testing.T) {
	a := lang.UnitID{"calc", "TestA"}
	after := State{Result: lang.Amber, Cause: "timeout", Units: map[lang.UnitID]bool{a: false}, Cut: map[lang.UnitID]time.Duration{a: 12 * time.Second}}

	v := Transition(lang.Test, State{}, after).Verdict

	if want := cutText("calc TestA (12s)"); !strings.HasSuffix(v.Reason, want) {
		t.Errorf("got %s: %q, want it to end with %q", v.Cause, v.Reason, want)
	}
}

// A deny after a run that cut tests at their limits names each with its
// limit, MaxListed of them, and says that the edit may be tried again
// (#1458). A test that passed when it ran again, or a run that no limit
// ended, gives no hint.
func TestDenyNamesTheTestsCutAtTheirLimits(t *testing.T) {
	a, b := lang.UnitID{"calc", "TestA"}, lang.UnitID{"calc", "TestB"}
	full, many, limits, named := map[lang.UnitID]bool{}, map[lang.UnitID]bool{}, map[lang.UnitID]time.Duration{}, []string{}
	for i := range MaxListed + 1 {
		u := lang.UnitID{"calc", fmt.Sprintf("Test%02d", i)}
		full[u], many[u], limits[u] = i == MaxListed, false, 12*time.Second
		named = append(named, u[0]+" "+u[1]+" (12s)")
	}
	cut := map[lang.UnitID]time.Duration{a: 12 * time.Second, b: 34 * time.Second}
	red := State{Result: lang.Red, Units: map[lang.UnitID]bool{a: true, b: false}}
	for _, tc := range []struct {
		name          string
		before, after State
		hint          string // none if empty
	}{
		{"on green", State{Result: lang.Green}, State{Result: lang.Amber, Cause: "timeout", Units: map[lang.UnitID]bool{b: false, a: false}, Cut: cut}, cutText("calc TestA (12s), calc TestB (34s)")},
		{"on red, one that passed", red, State{Result: lang.Amber, Cause: "timeout", Units: map[lang.UnitID]bool{a: false, b: true}, Cut: cut}, cutText("calc TestA (12s)")},
		{"on amber, the failing one", State{Result: lang.Amber, Cause: "compile-error", Units: red.Units}, State{Result: lang.Amber, Cause: "timeout", Units: map[lang.UnitID]bool{a: true, b: false}, Cut: cut}, cutText("calc TestB (34s)")},
		{"as many as listed", State{Result: lang.Green}, State{Result: lang.Amber, Cause: "timeout", Units: full, Cut: limits}, cutText(strings.Join(named[:MaxListed], ", "))},
		{"more than listed", State{Result: lang.Green}, State{Result: lang.Amber, Cause: "timeout", Units: many, Cut: limits}, cutText(strings.Join(named[:MaxListed], ", ") + " and 1 more")},
		{"failed when run again", State{Result: lang.Green}, State{Result: lang.Red, Units: map[lang.UnitID]bool{a: false}, Cut: cut}, ""},
		{"no limit of a test", State{Result: lang.Green}, State{Result: lang.Amber, Cause: "timeout", Units: map[lang.UnitID]bool{a: false}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := Transition(lang.Production, tc.before, tc.after).Verdict

			if _, got, _ := strings.Cut(v.Reason, "; stopped"); v.Reason == "" || got != strings.TrimPrefix(tc.hint, "; stopped") {
				t.Errorf("got %s: %q, want it to end with %q", v.Cause, v.Reason, tc.hint)
			}
		})
	}
}
