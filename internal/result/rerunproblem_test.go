package result

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A rerun that cannot run the tools tells the problem with its event, so the
// metrics tell a tool failure from a package that fails (#1218).
func TestRerunInLogsTheProblem(t *testing.T) {
	c := config()
	heard := hear(&c)
	c.ExecPrefix = filepath.Join(t.TempDir(), "no-such-exec")

	rerunIn(toy.Toy{}, c, t.TempDir())([]lang.Unit{{Package: ".", Test: "test_add"}})

	reruns := eventsOf[domainevent.RerunRan](heard)
	if !slices.ContainsFunc(reruns, func(e domainevent.RerunRan) bool { return e.Problem != "" }) {
		t.Errorf("heard the reruns %+v, want one with a problem", reruns)
	}
}
