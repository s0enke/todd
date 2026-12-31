package plain

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// The command for an unseen tree gets the run's limit and each asked unit once.
func TestUnseenMapsAsksForTheUnitsOnce(t *testing.T) {
	t.Parallel()
	c := runner.LoadConfig()
	c.TestTimeout = 42 * time.Second
	l := toytest.TellsUnseen{Limit: new(time.Duration), Only: new([]lang.Unit)}
	add := lang.Unit{Package: ".", Test: "test_add"}

	UnseenMaps{Maps: Maps{L: l, C: c, Dir: t.TempDir()}, B: l}.Units("", nil, []lang.Unit{add, add})

	if *l.Limit != c.TestTimeout || !slices.Equal(toytest.NamesOf(*l.Only), []string{"test_add"}) {
		t.Errorf("asked with limit %v for %v, want %v and test_add once", *l.Limit, *l.Only, c.TestTimeout)
	}
}
