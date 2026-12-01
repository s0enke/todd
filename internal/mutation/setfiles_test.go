package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
)

// fileRun is a mutation run that reports the content of edited.txt in its
// tree as an escaped mutant's id.
type fileRun struct{ fingerprinted }

func (fileRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `echo "e $(cat edited.txt)" > report`}, "report"
}

// Set's run sees the files it is given in place (#980: each part's run
// gets them beside its own).
func TestSetRunsWithTheFilesGiven(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}

	survived, problem := Set(fingerprinted{}, fileRun{}, c, escaped, root, ".", map[string]string{"edited.txt": "E1"}, nil)

	if got := setIDs(survived); problem != "" || len(got) != 1 || got[0] != "E1" {
		t.Errorf("survived %q, problem %q; want E1, the edited file's", got, problem)
	}
}
