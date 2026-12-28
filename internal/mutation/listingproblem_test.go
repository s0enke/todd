package mutation

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// illegible is an adapter that cannot read a listing.
type illegible struct{ lang.Language }

func (illegible) ParseMutation([]byte) ([]lang.Mutant, error) {
	return nil, errors.New("a mutant without a diff")
}

// A listing that does not read is a problem, and no run without a mutant
// (#2135, Q101).
func TestAListingThatDoesNotReadIsAProblem(t *testing.T) {
	_, problem := helperRunOf(git.Adapter{}, illegible{}, runner.Config{}, t.TempDir(), ".", nil, []byte("listing"), helperRun{})

	if want := "todd could not read the mutation listing (a mutant without a diff)"; problem != want {
		t.Errorf("problem %q, want %q", problem, want)
	}
}
