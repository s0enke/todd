package added

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// oneMap is toy whose coverage map builds only once: the map after the
// edit, which Of loads first.
type oneMap struct {
	toy.Toy
	maps *atomic.Int32
}

func (k oneMap) Units(d time.Duration, units []lang.Unit) *lang.Analysis {
	if k.maps.Add(1) > 1 {
		return &lang.Analysis{Argv: []string{"sh", "-c", "exit 1"}}
	}
	return k.Toy.Units(d, units)
}

// A before-map that fails to load sends Of's mutation runs to the whole
// package for that reason, which the event tells (#1326, #1330). The cache
// dir is a file: each map load builds.
func TestOfLogsTheBeforeMapsProblem(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	cache := filepath.Join(t.TempDir(), "cache")
	if err := os.WriteFile(cache, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", cache)
	old := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": old,
	})
	conf := runner.LoadConfig()
	heard := hear(&conf)

	Of(runwire.Broker, git.Adapter{}, oneMap{maps: &atomic.Int32{}}, conf, root, "calc_test.toy", old+"test_add_again() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n")

	selected := eventsOf[domainevent.TestsSelected](heard)
	if len(selected) == 0 || !strings.HasPrefix(selected[0].Whole, "no map: ") {
		t.Errorf("selections %+v, want the first whole for the map's problem", selected)
	}
}
