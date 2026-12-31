package mutation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestSetPreambleOfWholePackage through SetBy (#1362): the whole package is
// one run, so its preamble is that run's (#974).
func TestSetByPreambleOfWholePackage(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	log := filepath.Join(t.TempDir(), "log")
	l := preparing{log: log, script: "echo 7 > pre"}
	tool := resolveRun{script: "echo 'e e1' > report"}
	c := runner.Config{MutationTimeout: time.Minute}

	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, nil); problem != "" {
		t.Fatal(problem)
	}

	argv, _ := tool.Mutation(".", nil)
	b, _ := os.ReadFile(log)
	if want := "preamble " + strings.Join(argv, " "); !strings.HasPrefix(string(b), want+"\n") {
		t.Errorf("log %q, want first %q", b, want)
	}
}
