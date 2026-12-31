package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A call judged as a Write says which kind of file it wrote (#1451): the
// allow's hint names a test edit's step in other words than a production
// edit's.
func TestJudgeBashOfAWriteNamesTheKindOfItsFile(t *testing.T) {
	s := judgeBashRun(t, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"# a note\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "write" || got.Kind != lang.Test {
		t.Errorf("got route %q, kind %v; want write, kind %v", got.Route, got.Kind, lang.Test)
	}
}
