package check

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// oldCodeUnread is toy whose PackagesOf cannot read the listing of a tree
// that has the new package gen beside the calc.toy of the base.
type oldCodeUnread struct{ toy.Toy }

func (l oldCodeUnread) DepsCommand() []string {
	return append([]string{"sh", "-c", `[ -e gen/gen.toy ] && grep -qF '$1 + $2' calc.toy && echo unread; exec "$@"`, "sh"}, l.Toy.DepsCommand()...)
}

func (l oldCodeUnread) PackagesOf(stdout []byte, files []string) (map[string]string, error) {
	if bytes.HasPrefix(stdout, []byte("unread\n")) {
		return nil, errors.New("no JSON on the base")
	}
	return l.Toy.PackagesOf(stdout, files)
}

// A checkpoint whose changed tests todd cannot judge on the base's production
// code, because it cannot read the listing there, is a todd-error (#2201,
// Q104). Read as red, the change would meet the rule for red, which asks for
// less.
func TestCheckpointWhoseListingOnTheBaseIsUnread(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": namelessTest})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), namelessTest+"test_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "gen/gen.toy"), "#toy:build ignore\ngen() {\n\t:\n}\n")

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, oldCodeUnread{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD")

	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "no JSON on the base") {
		t.Errorf("got %+v, want todd-error with the message of the listing", v)
	}
}
