package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// noListing is an adapter with lang.Language's methods only: toy without
// its listing (#1409).
type noListing struct{ lang.Language }

// An adapter without a dependency listing per package's tests has no
// reach (#1390): nil, unknown, which an empty map (nothing) is not.
func TestListReachOfAnAdapterWithoutAListingIsNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	c := runner.Config{TestTimeout: time.Minute}

	var reach map[string]map[string]bool
	panicked := true
	func() {
		defer func() { _ = recover() }()
		reach = ListReachBy(git.Adapter{}, noListing{toy.Toy{}}, c, root, "calc.toy", "", []string{"."})
		panicked = false
	}()

	if panicked || reach != nil {
		t.Errorf("reach %v, panicked %v; want none", reach, panicked)
	}
}
