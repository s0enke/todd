package mutation

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestFunctionsRunInParts through SetBy (#1362): one listing of the
// functions, then parts that each run them all but skip the other parts'
// mutants (#980); a listing that fails is the problem, and nothing runs.
func TestSetByFunctionsRunInParts(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}
	log := filepath.Join(t.TempDir(), "log")
	l := funcsListing{partResolving{resolving{fingerprinted: fingerprinted{}}, "printf 'k A1\\nk A2\\nk A3\\nk A4\\nk A5\\nk B1\\nk X\\n' > report", log}}

	survived, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(skewedRun{log: log}, c, root), c, escaped, root, ".", nil, []string{"B", "A"})

	b, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var ran, parts []string
	for _, line := range lines {
		if id, ok := strings.CutPrefix(line, "run "); ok {
			ran = append(ran, id)
		}
		if arg, ok := strings.CutPrefix(line, "part "); ok {
			parts = append(parts, arg)
		}
	}
	slices.Sort(ran)
	all := []string{"A1", "A2", "A3", "A4", "A5", "B1"}
	if got := setIDs(survived); problem != "" || !slices.Equal(got, all) {
		t.Errorf("survived %q, problem %q; want %q", got, problem, all)
	}
	if lines[0] != "list A,B" || slices.Contains(lines[1:], "list A,B") || !slices.Equal(ran, all) {
		t.Errorf("log %q; want one listing of A, B first, each mutant run once", lines)
	}
	if want := slices.Repeat([]string{"A,B skipping"}, runtime.GOMAXPROCS(0)); !slices.Equal(parts, want) {
		t.Errorf("runs %q, want %d parts of A, B, each skipping the others", parts, len(want))
	}

	broken := funcsListing{partResolving{l.resolving, "exit 3", filepath.Join(t.TempDir(), "log")}}
	if _, problem := SetBy(runwire.Broker, git.Adapter{}, broken, plainSelection(skewedRun{log: broken.log}, c, root), c, escaped, root, ".", nil, []string{"A", "B"}); !strings.HasPrefix(problem, "the mutation tool failed (exit 3)") {
		t.Errorf("a failing listing: problem %q, want the tool's failure", problem)
	}
	if b, _ := os.ReadFile(broken.log); strings.Contains(string(b), "run ") {
		t.Errorf("a failing listing: log %q, want no run", b)
	}
}
