package mutation

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// funcsListing is a partResolving whose listing logs "list <funcs>", the
// functions it was given.
type funcsListing struct{ partResolving }

func (p funcsListing) MutantList(_ string, funcs []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf("echo list %s >> %s; %s", strings.Join(funcs, ","), p.log, p.list)}, "report"
}

// skewedRun is a mutation run of the functions it is given (its first
// argument) whose mutants are A1 to A5 of function A and B1 of B: it
// reports each one .skip does not list escaped and logs "run <id>" to the
// file log, then "part <its arguments>".
type skewedRun struct {
	lang.Language
	log string
}

func (r skewedRun) Mutation(_ string, funcs []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf(`: >> report; for id in A1 A2 A3 A4 A5 B1; do grep -qx "$id" .skip 2>/dev/null && continue; echo "e $id" >> report; echo "run $id" >> %s; done; echo "part $*" >> %s`, r.log, r.log), "sh", strings.Join(funcs, ",")}, "report"
}

// A pass one of some functions splits into GOMAXPROCS parts too (#1042),
// as a whole package's does (#980): function A holds most mutants, so a
// run per function would leave A's the critical path. One listing of the
// functions, then each part runs them all but skips the other parts'
// mutants, so every mutant runs once. The listing may hold more than the
// run, as a diff mode run only runs the changed lines: X only lands in a
// part's skip list. A listing that fails is the problem, and nothing runs.
func TestFunctionsRunInParts(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}
	log := filepath.Join(t.TempDir(), "log")
	l := funcsListing{partResolving{resolving{fingerprinted: fingerprinted{}}, "printf 'k A1\\nk A2\\nk A3\\nk A4\\nk A5\\nk B1\\nk X\\n' > report", log}}

	survived, problem := Set(l, skewedRun{log: log}, c, escaped, root, ".", nil, []string{"B", "A"})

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
	if _, problem := Set(broken, skewedRun{log: broken.log}, c, escaped, root, ".", nil, []string{"A", "B"}); !strings.HasPrefix(problem, "the mutation tool failed (exit 3)") {
		t.Errorf("a failing listing: problem %q, want the tool's failure", problem)
	}
	if b, _ := os.ReadFile(broken.log); strings.Contains(string(b), "run ") {
		t.Errorf("a failing listing: log %q, want no run", b)
	}
}
