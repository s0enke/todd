package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// printsAndFails is toy whose units command prints four lines on stdout,
// nothing on stderr, and fails.
type printsAndFails struct{ toy.Toy }

func (printsAndFails) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", "printf 'a\\nb\\nc\\nd\\n'; exit 3"}}
}

// A coverage run that fails with nothing on stderr says the end of its
// stdout: an exec prefix may print its error there (#2097).
func TestCoverageUnitsOfAFailedCommandSaysItsStdout(t *testing.T) {
	t.Parallel()

	_, _, err, _, _ := CoverageUnits(printsAndFails{}, ConfigFrom(nil), nil, t.TempDir())

	if want := (ErrTestCommand{3, "b | c | d"}); err != want {
		t.Errorf("got %v, want %v", err, want)
	}
}
