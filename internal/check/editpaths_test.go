package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// An edit of a file that is no code is allowed as other, and one of a file
// outside the project is todd's own error, both before any run.
func TestCheckEditOfOtherOrOutsideFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2")})

	other := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "README.md", "# calc\n")
	outside := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "../x.toy", toyTreeAdd("$1 + $2"))

	if other.Verdict != "allow" || other.Cause != "other" {
		t.Errorf("README.md: got %+v, want allow other", other)
	}
	if outside.Verdict != "deny" || outside.Cause != "todd-error" || !strings.Contains(outside.Reason, "not inside the project") {
		t.Errorf("../x.toy: got %+v, want deny todd-error, not inside the project", outside)
	}
}
