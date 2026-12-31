package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A path in .toddignore counts from the top of the repo, also for a file that
// only the judged tree has, in a project below the top (#978): as git matches
// the project's files.
func TestCheckTreeOfToddignorePathCountsFromTheRepoTop(t *testing.T) {
	for line, verdict := range map[string]string{"sub/gen/x.toy\n": "allow", "gen/x.toy\n": "deny"} {
		top := subdirProject(t, "add() {\n\techo $(($1 + $2))\n}\n")
		tree := treeWith(t, top, map[string]string{
			"sub/calc.toy":    "add() {\n\techo $(($2 + $1))\n}\n",
			"sub/gen/x.toy":   "gen() {\n\techo untested\n}\n",
			"sub/.toddignore": line,
		})

		got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), filepath.Join(top, "sub"), "HEAD", tree)

		if got.Verdict != verdict {
			t.Errorf(".toddignore %q: got %s %q (%s), want %s", line, got.Verdict, got.Cause, got.Reason, verdict)
		}
	}
}
