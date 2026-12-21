package runner

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// testsAnswer is toy answering Stand (#857): its command prints a test's
// name, and ParseStanding makes that test stand for the asked line.
type testsAnswer struct{ toy.Toy }

func (testsAnswer) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"echo", "TestProvided"}}
}

func (testsAnswer) ParseStanding(stdout []byte) (map[lang.Line]lang.Stand, error) {
	return map[lang.Line]lang.Stand{{File: "asked"}: {Tests: []lang.Unit{{Package: "p", Test: strings.TrimSpace(string(stdout))}}}}, nil
}

// Standing gives the tests an adapter's answer names.
func TestStandingGivesTheTests(t *testing.T) {
	t.Parallel()

	got, err := Standing(toddignore.VCS, testsAnswer{}, ConfigFrom(nil), t.TempDir(), nil)([]lang.Line{{File: "decl.toy", Line: 3}})

	want := []lang.Unit{{Package: "p", Test: "TestProvided"}}
	if err != nil || !slices.EqualFunc(got[lang.Line{File: "asked"}].Tests, want, func(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }) {
		t.Errorf("got %v (%v), want tests %v", got, err, want)
	}
}
