package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A package whose tests no longer build is named once, however many of its
// tests passed before (#1255).
func TestBreakBuildNamesPackageOnce(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", ""}: false, {"p", "TestAdd"}: true, {"p", "TestSub"}: true}}
	after := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", ""}: false}}
	reason := Transition(lang.Production, before, after).Verdict.Reason
	if !strings.HasPrefix(reason, "this edit stops the tests of p from building,") {
		t.Errorf("reason = %q", reason)
	}
}
