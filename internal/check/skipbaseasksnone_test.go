package check

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// With no failing unit the skip base's judgement needs no changed test's
// package, so it does not ask the language, whose command can cost a copy of
// the tree and a run (#1917).
func TestSkipBaseAsksForNoPackageWithNothingFailing(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"sub/sub_test.toy": "test_add() {\n\t:\n}\n"})
	var asked []string
	l := packager{mapless{toy.Toy{}}, nil, &asked}
	if err := base.Skipped(git.Adapter{}, l, root); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"sub/sub_test.toy": "test_add() {\n\ttrue\n}\n"}
	after := judge.State{Result: lang.Green, Units: map[lang.UnitID]bool{{"sub", "test_add"}: true}}

	v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, l, runner.ForEdit(git.Adapter{}, skipBaseConfig(), l, root), root, files, after)

	if ok || len(asked) > 0 {
		t.Errorf("got %+v, %v, asked for %q; want no verdict and no ask", v, ok, asked)
	}
}
