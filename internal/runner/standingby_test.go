package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// linesAnswer is answers as a new test's own fake: a standing that
// answers lines only.
type linesAnswer struct{ answers }

// StandingBy gives a lines-only answer as Stand (#857): its lines, no
// tests; a language without the answer has none.
func TestStandingByGivesLinesAsStand(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	fixture.WriteFile(t, root+"/calc.toy", "old\n")
	c := ConfigFrom(nil)

	got, err := StandingBy(linesAnswer{}, c, root, map[string]string{"calc.toy": "edited\n"})([]lang.Line{{File: "decl.toy", Line: 3}})

	st := got[lang.Line{File: "asked"}]
	if want := []lang.Line{{File: "decl.toy"}, {File: "edited"}}; err != nil || !slices.Equal(st.Lines, want) || st.Tests != nil {
		t.Errorf("got %v (%v), want lines %v, no tests", got, err, want)
	}
	if StandingBy(toy.Toy{}, c, root, nil) != nil {
		t.Error("toy has no standing answer, want no standing func")
	}
}
