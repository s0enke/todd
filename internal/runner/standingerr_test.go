package runner

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
)

// unstartable is answers whose command cannot start.
type unstartable struct{ answers }

func (unstartable) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"todd-no-such-command"}}
}

// An answer that cannot be had is an error, not an empty answer: no copy
// of root, or a command that does not start (#852).
func TestStandingFails(t *testing.T) {
	t.Parallel()
	c := ConfigFrom(nil)
	for name, run := range map[string]struct {
		l    lang.Language
		root string
	}{
		"no root":             {answers{}, filepath.Join(t.TempDir(), "missing")},
		"command won't start": {unstartable{}, t.TempDir()},
	} {
		if got, err := Standing(toddignore.VCS, run.l, c, run.root, nil)([]lang.Line{{File: "decl.toy", Line: 3}}); err == nil {
			t.Errorf("%s: got %v, want an error", name, got)
		}
	}
}
