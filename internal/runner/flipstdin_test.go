package runner

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// flipperStdin is flipper whose command prints what it gets on stdin.
type flipperStdin struct{ flipper }

func (flipperStdin) FlipCommand(string, map[string][]string) *lang.Analysis {
	return &lang.Analysis{Stdin: []byte(`{"piped":"noflip"}`), Argv: []string{"cat"}}
}

// The interface-flip command gets its Stdin on stdin (#1808).
func TestFlipPassesStdin(t *testing.T) {
	t.Parallel()

	got, err := Flip(git.Adapter{}, flipperStdin{}, ConfigFrom(nil), t.TempDir(), nil)("pkg", nil)

	if err != nil || !maps.Equal(got, map[string]bool{"piped": true}) {
		t.Errorf("got %v (%v), want {piped:true}", got, err)
	}
}
