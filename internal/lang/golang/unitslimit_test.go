package golang

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The helper's list gives a unit with a limit of its own that limit, as go
// test's -timeout takes it, and one without none (#1458).
func TestUnitsListsAUnitsLimit(t *testing.T) {
	t.Parallel()
	only := []lang.Unit{{Package: "p", Test: "TestTimed", Limit: 12 * time.Second}, {Package: "p", Test: "TestNew"}}

	got := string(Go{}.Units(time.Minute, only).Files[".todd-units/only.json"])

	if want := `[{"Package":"p","Test":"TestTimed","Limit":"12s"},{"Package":"p","Test":"TestNew"}]`; got != want {
		t.Errorf("only.json %s, want %s", got, want)
	}
}
