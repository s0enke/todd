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

// partResolving is a resolving toy whose whole-package runs split by its
// listing: list, a script that writes the listing (a line "k <id>" per
// mutant), logs "list" to the file log. Part k of n is the ids at k, k+n,
// ... of the sorted listing; its run skips the other ids, listed in the
// file .skip.
type partResolving struct {
	resolving
	list, log string
}

var _ lang.Partitioner = partResolving{}

func (p partResolving) MutantList(string, []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf("echo list >> %s; %s", p.log, p.list)}, "report"
}

func (partResolving) Parts(listing []byte, n int) ([]map[string]string, error) {
	ids := reportIDs(listing, "k")
	if len(ids) == 0 {
		return nil, fmt.Errorf("no mutant listed")
	}
	slices.Sort(ids)
	parts := make([]map[string]string, n)
	for k := range parts {
		var skip []string
		for i, id := range ids {
			if i%n != k {
				skip = append(skip, id)
			}
		}
		parts[k] = map[string]string{".skip": strings.Join(skip, "\n") + "\n"}
	}
	return parts, nil
}

func (partResolving) Part(argv []string) []string {
	return append(slices.Clone(argv), "skipping")
}

// ParseUnconfirmed: none; an empty part's report is no error.
func (partResolving) ParseUnconfirmed([]byte) ([]lang.Mutant, error) { return nil, nil }

// escaped are report b's escaped mutants; an empty report has none.
func escaped(b []byte) ([]lang.Mutant, error) {
	var ms []lang.Mutant
	for _, id := range reportIDs(b, "e") {
		ms = append(ms, lang.Mutant{ID: id})
	}
	return ms, nil
}

// partsRun is a whole-package mutation run of the mutants A, B, C and V
// (a package-level var's, outside any function, #940): it reports each one
// .skip does not list escaped and logs "run <id>" to the file log, then
// "part <its first argument>".
type partsRun struct {
	lang.Language
	log string
}

func (r partsRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf(`: >> report; for id in A B C V; do grep -qx "$id" .skip 2>/dev/null && continue; echo "e $id" >> report; echo "run $id" >> %s; done; echo "part $1" >> %s`, r.log, r.log), "sh"}, "report"
}

// A whole package's pass one splits into GOMAXPROCS runs for an adapter
// that partitions it (#980): one listing, then each run skips every other
// part's mutants, so every listed mutant runs once, one outside any
// function too (#940). The parts are stored apart, so the next check runs
// neither the listing nor a part. A listing that fails or does not read
// is the problem, not a run of the whole package in one.
func TestWholePackageRunsInParts(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	log := filepath.Join(t.TempDir(), "log")
	l := partResolving{resolving{fingerprinted: fingerprinted{}}, "printf 'k V\\nk C\\nk A\\nk B\\n' > report", log}
	tool := partsRun{log: log}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

		survived, problem := Set(l, tool, c, escaped, root, ".", nil, nil)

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
	if _, problem := List(listOnly, c, root, nil, ".", nil); problem != "" {
		t.Fatal(problem)
	}
	if b, _ := os.ReadFile(listOnly.log); string(b) != "list\n" {
		t.Errorf("a listing: log %q, want one listing, not in parts", b)
	}

	byFuncs := partResolving{l.resolving, l.list, filepath.Join(t.TempDir(), "log")}
	runs := filepath.Join(t.TempDir(), "runs")
	c.Outcomes = nil
	if _, problem := Set(byFuncs, funcsRun{runs: runs}, c, parseStatus("e"), root, ".", nil, []string{"A", "B"}); problem != "" {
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
		if _, problem := Set(broken, partsRun{log: broken.log}, c, escaped, root, ".", nil, nil); !strings.HasPrefix(problem, bad.want) {
			t.Errorf("listing %q: problem %q, want %q", bad.list, problem, bad.want)
		}
		if b, _ := os.ReadFile(broken.log); strings.Contains(string(b), "run ") {
			t.Errorf("listing %q: log %q, want no run", bad.list, b)
		}
	}
}
