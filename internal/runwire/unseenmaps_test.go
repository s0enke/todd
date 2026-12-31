package runwire

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// Only the question of a tree that todd has not run asks the adapter for the
// command that builds what no test needs: a normal check makes no extra build
// (#2059). An adapter without such a command gets Units for both.
func TestMapsAsksForTheUnseenTreesCommand(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	for name, c := range map[string]struct {
		l      lang.Language
		unseen bool
		cause  string
	}{
		"unseen":                        {toytest.TellsUnseen{Limit: new(time.Duration), Only: new([]lang.Unit)}, true, "compile-error"},
		"a normal check":                {toytest.TellsUnseen{Limit: new(time.Duration), Only: new([]lang.Unit)}, false, ""},
		"unseen, no command of its own": {toytest.SeenOnly{}, true, ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
			conf := runner.LoadConfig()
			conf.Cache = t.TempDir()

			a := runner.Maps(runner.Kept, git.Adapter{}, c.l, conf).Map(testrun.MapQ{Root: root, Unseen: c.unseen})

			if a.Cause != c.cause || (a.Problem != "") != (c.cause != "") {
				t.Errorf("got %+v, want cause %q", a, c.cause)
			}
		})
	}
}
