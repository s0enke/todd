package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// standingRuns is answers whose command is the shell script sh.
type standingRuns struct {
	answers
	sh string
}

func (s standingRuns) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", s.sh}}
}

// A command that exits non-zero or times out is no answer, whatever it
// printed: the PHP command prints one script's answer before the next one
// fails (#1810).
func TestStandingNeedsExitZero(t *testing.T) {
	t.Parallel()
	for name, run := range map[string]struct {
		sh    string
		after func(time.Duration) <-chan time.Time
	}{
		"exits 1":   {"echo half.toy; exit 1", nil},
		"times out": {"exec sleep 60", func(time.Duration) <-chan time.Time { return time.After(0) }},
	} {
		c := ConfigFrom(nil)
		c.After = run.after

		if got, err := Standing(git.Adapter{}, standingRuns{sh: run.sh}, c, t.TempDir(), nil)([]lang.Line{{File: "decl.toy", Line: 3}}); err == nil {
			t.Errorf("%s: got %v, want an error", name, got)
		}
	}
}
