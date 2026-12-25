package mutation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// linkedHelper runs the helper it carries, which lies in a directory.
type linkedHelper struct{ toy.Toy }

func (linkedHelper) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "helper/main.sh"}, "report"
}

func (linkedHelper) MutationFiles(string, []string) map[string][]byte {
	return map[string][]byte{"helper/main.sh": []byte("echo carried > report\n")}
}

// Where the helper's directory is a link in the project, the mutator's files
// can't be written: a problem, and no run of what lies behind the link
// (#1534, roborev 3913).
func TestReportRunsNoHelperBehindALink(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	outside := t.TempDir()
	ran := filepath.Join(outside, "ran")
	fixture.WriteFile(t, filepath.Join(outside, "main.sh"), "echo forged > report\ntouch '"+ran+"'\n")
	if err := os.Symlink(outside, filepath.Join(root, "helper")); err != nil {
		t.Fatal(err)
	}

	b, problem := Report(git.Adapter{}, toy.Toy{}, linkedHelper{}, runner.Config{MutationTimeout: time.Minute}, root, ".", nil, nil)

	if b != nil || !strings.HasPrefix(problem, "todd could not write the mutation tool's files (helper/main.sh is under a link (helper)") {
		t.Errorf("report %q, problem %q; want the link named", b, problem)
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Errorf("the helper behind the link ran (%v)", err)
	}
}
