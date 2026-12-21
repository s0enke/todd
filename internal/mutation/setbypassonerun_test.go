package mutation

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// TestSetPassOneSendsTheLimit through SetBy (#1362): a run without a
// selection carries Q84's limit for the preamble's timed run (#1135).
func TestSetByPassOneSendsTheLimit(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	var got lang.PassOneRun
	l := limitCapturingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\n' > report"}}, &got}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	if want := runner.Limit(7 * time.Millisecond); got.Limit != want || got.Tests != nil {
		t.Errorf("run limit %v, tests %v; want %v for all the tests", got.Limit, got.Tests, want)
	}
}

// TestSetPassOneLimitIsOfTheTimedRun through SetBy (#1362): pass one's
// limit is Q84's rule of the unmutated tests' timed run (#1075).
func TestSetByPassOneLimitIsOfTheTimedRun(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	var got lang.PassOneRun
	l := timedApartPassOne{limitCapturingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\n' > report"}}, &got}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	if want := runner.Limit(7 * time.Second); got.Limit != want {
		t.Errorf("run limit %v, want %v of the timed run", got.Limit, want)
	}
}

// TestSetPassOneSendsMutatedFiles through SetBy (#1362): core applies each
// listed mutant's diff and sends the mutated file by mutant ID (#1137).
func TestSetByPassOneSendsMutatedFiles(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	l := newListedPassOne(t, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got)
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	if want := map[string]string{"L1": "add() {\n:\n}\n"}; !maps.Equal(got.Mutated, want) {
		t.Errorf("mutated %v; want %v", got.Mutated, want)
	}
}

// TestSetPassOneReportsAnUnappliableDiff through SetBy (#1362): a listed
// mutant whose diff does not apply is a problem (#1137).
func TestSetByPassOneReportsAnUnappliableDiff(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	l := newListedPassOne(t, "@@ -2 +2 @@\n-\tno such line\n+:\n", &got)
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	_, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if !strings.HasPrefix(problem, "todd could not apply the mutant calc.toy:2 statement/remove") {
		t.Errorf("problem %q; want the diff that does not apply", problem)
	}
}

// TestSetPassOneStoresOnlyReadReports through SetBy (#1362): a helper
// report that does not parse is not stored (Q74, #350), so the next check
// runs the helper again.
func TestSetByPassOneStoresOnlyReadReports(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	runs := filepath.Join(dir, "runs")
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "echo x >> " + runs + "; printf 'e e1\\nk k1\\n' > report"}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	unparsable := func([]byte) ([]lang.Mutant, error) { return nil, errors.New("unparsable report") }

	for pass := 0; pass < 2; pass++ {
		SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, unparsable, root, ".", nil, []string{"A"})
	}

	if b, err := os.ReadFile(runs); err != nil || strings.Count(string(b), "x") != 2 {
		t.Errorf("helper runs %q (err %v); want two, an unparsed report not stored", b, err)
	}
}

// TestSetPassOneLogsVetFindings and TestSetPassOneLogsVetStats through
// SetBy (#1362): the "pass 1 stats" line carries the helper's vet findings
// by analyzer, its vet views and its vet time (#1276).
func TestSetByPassOneLogsVet(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{VetFindings: map[string]int{"composites": 3}, VetViews: 2, VetMs: 30}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := metricsNamed(t, c.Metrics, "pass 1 stats")
	if want := map[string]any{"composites": float64(3)}; len(lines) != 1 || !reflect.DeepEqual(lines[0]["vetFindings"], want) || lines[0]["vetViews"] != float64(2) || lines[0]["vetMs"] != float64(30) {
		t.Errorf("pass 1 stats lines = %v; want one with vetFindings %v, vetViews 2, vetMs 30", lines, want)
	}
}
