package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// answersStdin is answers whose command prints what it gets on stdin.
type answersStdin struct{ answers }

func (answersStdin) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Stdin: []byte("piped.toy\n"), Argv: []string{"cat"}}
}

// The standing command gets its Stdin on stdin (#1810).
func TestStandingPassesStdin(t *testing.T) {
	t.Parallel()

	got, err := Standing(git.Adapter{}, answersStdin{}, ConfigFrom(nil), t.TempDir(), nil)([]lang.Line{{File: "decl.toy", Line: 3}})

	want := []lang.Line{{File: "piped.toy"}}
	if err != nil || !slices.Equal(got[lang.Line{File: "asked"}].Lines, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
