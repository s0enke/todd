package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// flipperBy is flipper with the command argv.
type flipperBy struct {
	flipper
	argv []string
}

func (f flipperBy) FlipCommand(string, map[string][]string) *lang.Analysis {
	return &lang.Analysis{Argv: f.argv}
}

// A command that fails or times out is no answer, whatever it printed
// (Q148, #1808).
func TestFlipOfACommandWithoutAnAnswer(t *testing.T) {
	t.Parallel()
	cut := ConfigFrom(nil)
	cut.After = toytest.FireNow // the limit fires at once
	for name, run := range map[string]struct {
		c    Config
		argv []string
	}{
		"failed":    {ConfigFrom(nil), []string{"sh", "-c", `echo '{"box":"noflip"}'; exit 1`}},
		"timed out": {cut, []string{"sleep", "60"}},
	} {
		if got, err := Flip(git.Adapter{}, flipperBy{argv: run.argv}, run.c, t.TempDir(), nil)("pkg", nil); err == nil || got != nil {
			t.Errorf("%s: got %v (%v), want an error alone", name, got, err)
		}
	}
}
