package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A two-file call the tree check keeps moves the record to the tree on
// disk, as an edit's green verdict moves it (#1565): the next call starts
// from a tree that is the last green.
func TestJudgeBashOfTwoFilesKeptMovesTheRecord(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause string
		files map[string]string
	}{
		{name: "comments", cause: "code-unchanged", files: map[string]string{
			"calc.toy":      bashWriteFiles["calc.toy"] + "# a note\n",
			"calc_test.toy": bashWriteFiles["calc_test.toy"] + "# a note\n",
		}},
		{name: "refactor", cause: "refactor", files: map[string]string{
			"calc.toy":      "add() {\n\techo \"$(($1 + $2))\"\n}\n",
			"calc_test.toy": bashWriteFiles["calc_test.toy"] + "# a note\n",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := judgeBashRun(t, func(root string) {
				for name, content := range tc.files {
					fixture.WriteFile(t, filepath.Join(root, name), content)
				}
			})

			got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

			if got.Route != "tree" || got.Verdict.Verdict != "allow" || got.Verdict.Cause != tc.cause || got.Reason != "" {
				t.Fatalf("got route %q, %s %q, put back %q; want tree, allow %s, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason, tc.cause)
			}
			r, ok := base.Load(s.Root)
			if !ok {
				t.Fatal("no record after the call")
			}
			if changed := r.ChangedBy(git.Adapter{}, s.Root); len(changed) != 0 {
				t.Errorf("files that differ from the record: %v, want none", changed)
			}
		})
	}
}
