package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// The conversion command gets its Stdin on stdin (#1808).
func TestConversionsPassesStdin(t *testing.T) {
	t.Parallel()

	got, err := Conversions(git.Adapter{}, convertsStdin{}, ConfigFrom(nil), t.TempDir(), nil)(nil)

	if want := []lang.Line{{File: "piped.toy"}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

// convertsStdin is converts whose command prints what it gets on stdin, and
// whose parser gives the one line of it.
type convertsStdin struct{ converts }

func (convertsStdin) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Stdin: []byte("piped.toy"), Argv: []string{"cat"}}
}

func (convertsStdin) ParseConversions(stdout []byte) ([]lang.Line, error) {
	return []lang.Line{{File: string(stdout)}}, nil
}
