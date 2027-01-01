package mutation

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// TestSetPassOneSendsMutatedFiles through SetBy (#1362): core applies each
// listed mutant's diff and sends the mutated file by mutant ID (#1137).
func TestSetByPassOneSendsMutatedFiles(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	l := newListedPassOne(t, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got)
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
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

	_, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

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
		setByAnswering(l, plainSelection(l, c, root), c, unparsable, root, ".", nil, []string{"A"})
	}

	if b, err := os.ReadFile(runs); err != nil || strings.Count(string(b), "x") != 2 {
		t.Errorf("helper runs %q (err %v); want two, an unparsed report not stored", b, err)
	}
}

// TestSetPassOneLogsVetFindings and TestSetPassOneLogsVetStats through
// SetBy (#1362): the PassOneStatsRead event carries the helper's vet findings
// by analyzer, its vet views and its vet time (#1276).
func TestSetByPassOneLogsVet(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{VetFindings: map[string]int{"composites": 3}, VetViews: 2, VetMs: 30}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	var heard domaineventtest.Memory
	c.Events = &heard

	if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	stats := eventsOf[domainevent.PassOneStatsRead](&heard)
	if want := map[string]int{"composites": 3}; len(stats) != 1 || !maps.Equal(stats[0].VetFindings, want) || stats[0].VetViews != 2 || stats[0].VetMs != 30 {
		t.Errorf("PassOneStatsRead events = %+v; want one with VetFindings %v, VetViews 2, VetMs 30", stats, want)
	}
}
