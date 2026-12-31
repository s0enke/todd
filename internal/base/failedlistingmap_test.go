package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A map whose listing failed carries no deps and no marks (#1684): its
// "no test package" is no answer, so the base's tree is listed once.
func TestLastGreenTestPackagesListsPastAMapWhoseListingFailed(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root, m := vcstest.Committed(t, map[string]string{"calc.toy": add})
	fixture.WriteFile(t, filepath.Join(root, "helper", "h.toy"), markedHelper)
	m.Paths = append(m.Paths, "helper/h.toy")
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{}); err != nil { // deps nil: the listing failed
		t.Fatal(err)
	}

	got, problem := LastGreenTestPackages(runwire.Kept, m, toy.Toy{}, toy.Toy{}, runner.LoadConfig(), root)

	if !slices.Equal(got, []string{"helper"}) || problem != "" {
		t.Errorf("got %q, problem %q; want the tree's helper", got, problem)
	}
}
