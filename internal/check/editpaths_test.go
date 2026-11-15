package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// An edit of a file that is no code is allowed as other, and one of a file
// outside the project is todd's own error, both before any run.
func TestCheckEditOfOtherOrOutsideFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": treeMod, "calc.go": treeAdd("a + b")})

	other := Check(golang.Go{}, runner.LoadConfig(), root, "README.md", "# calc\n")
	outside := Check(golang.Go{}, runner.LoadConfig(), root, "../x.go", treeAdd("a + b"))

	if other.Verdict != "allow" || other.Cause != "other" {
		t.Errorf("README.md: got %+v, want allow other", other)
	}
	if outside.Verdict != "deny" || outside.Cause != "todd-error" || !strings.Contains(outside.Reason, "not inside the project") {
		t.Errorf("../x.go: got %+v, want deny todd-error, not inside the project", outside)
	}
}
