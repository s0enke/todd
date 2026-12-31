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

// TestWholePackageRunsInParts through SetBy (#1362): a whole package's pass
// one splits into GOMAXPROCS runs for an adapter that partitions it (#980),
// each listed mutant runs once (#940), the parts are stored apart, and a
// listing that fails or does not read is the problem.
func TestSetByWholePackageRunsInParts(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	log := filepath.Join(t.TempDir(), "log")
	l := partResolving{resolving{fingerprinted: fingerprinted{}}, "printf 'k V\\nk C\\nk A\\nk B\\n' > report", log}
	tool := partsRun{log: log}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

		survived, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, escaped, root, ".", nil, nil)

		if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"A", "B", "C", "V"}) {
			t.Errorf("check %d: survived %q, problem %q; want A, B, C, V", check, got, problem)
		}
	}

	b, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var ran, parts []string
	for _, line := range lines {
		if id, ok := strings.CutPrefix(line, "run "); ok {
			ran = append(ran, id)
		}
		if arg, ok := strings.CutPrefix(line, "part"); ok {
			parts = append(parts, arg)
		}
	}
	slices.Sort(ran)
	if lines[0] != "list" || slices.Contains(lines[1:], "list") || !slices.Equal(ran, []string{"A", "B", "C", "V"}) {
		t.Errorf("log %q; want one listing first, each mutant run once, in the first check", lines)
	}
	if want := slices.Repeat([]string{" skipping"}, runtime.GOMAXPROCS(0)); !slices.Equal(parts, want) {
		t.Errorf("runs %q, want %d parts, each skipping the others", parts, len(want))
	}

	listOnly := partResolving{l.resolving, l.list, filepath.Join(t.TempDir(), "log")}
	if _, problem := List(git.Adapter{}, listOnly, c, root, nil, ".", nil); problem != "" {
		t.Fatal(problem)
	}
	if b, _ := os.ReadFile(listOnly.log); string(b) != "list\n" {
		t.Errorf("a listing: log %q, want one listing, not in parts", b)
	}

	byFuncs := partResolving{l.resolving, l.list, filepath.Join(t.TempDir(), "log")}
	runs := filepath.Join(t.TempDir(), "runs")
	c.Outcomes = nil
	if _, problem := SetBy(runwire.Broker, git.Adapter{}, byFuncs, plainSelection(funcsRun{runs: runs}, c, root), c, parseStatus("e"), root, ".", nil, []string{"A", "B"}); problem != "" {
		t.Fatal(problem)
	}
	listed, _ := os.ReadFile(byFuncs.log)
	if b, _ := os.ReadFile(runs); string(listed) != "list\n" || strings.Count(string(b), "\n") != runtime.GOMAXPROCS(0) {
		t.Errorf("functions A, B: listing %q, runs %q; want one listing, a run per part (#1042)", listed, b)
	}

	for _, bad := range []struct{ list, want string }{
		{"exit 3", "the mutation tool failed (exit 3)"},
		{"echo nothing > report", "todd could not read the mutation listing (no mutant listed)"},
	} {
		c.Outcomes = nil
		broken := partResolving{l.resolving, bad.list, filepath.Join(t.TempDir(), "log")}
		if _, problem := SetBy(runwire.Broker, git.Adapter{}, broken, plainSelection(partsRun{log: broken.log}, c, root), c, escaped, root, ".", nil, nil); !strings.HasPrefix(problem, bad.want) {
			t.Errorf("listing %q: problem %q, want %q", bad.list, problem, bad.want)
		}
		if b, _ := os.ReadFile(broken.log); strings.Contains(string(b), "run ") {
			t.Errorf("listing %q: log %q, want no run", bad.list, b)
		}
	}
}
