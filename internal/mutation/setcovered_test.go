package mutation

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A test-selecting run that carries its map sends the helper each listed
// mutant planned against its own covering tests (#1094), in place of the
// listing: test_add alone ran the mutant's line, so it runs at test_add's limit.
func TestSetPassOneSendsCoveredMutants(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	tool := running{Language: tr, t: tr, tests: []string{"test_add", "test_sub"}, limit: time.Minute, cov: cov}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	want := []lang.PassOneMutant{{Mutant: lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", ID: "L1"}, Tests: []string{"test_add"}, Limit: 12 * time.Second}}
	if got.Listing != nil || !reflect.DeepEqual(got.Mutants, want) {
		t.Errorf("listing %q, mutants %+v; want no listing, mutants %+v", got.Listing, got.Mutants, want)
	}
}

// unansweredPassOne is listedPassOne whose standing answer does not parse.
type unansweredPassOne struct {
	listedPassOne
	log string
}

func (k unansweredPassOne) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo asked >> "$1"`, "sh", k.log}}
}

func (unansweredPassOne) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return nil, errors.New("no answer")
}

// A plan whose standing lines todd cannot tell is Set's problem: the helper
// does not run (#1094).
func TestSetPassOneCoveredPlanProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := unansweredPassOne{listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}, filepath.Join(dir, "asked.log")}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	tool := running{Language: tr, t: tr, tests: []string{"test_sub"}, limit: time.Minute, cov: cov}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	_, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"add"})

	if problem == "" || got.Mutated != nil {
		t.Errorf("problem %q, helper sent %+v; want a problem and no helper run", problem, got)
	}
}

// A test-selecting run without a map (refactor's run of the passing tests)
// sends the helper the listing, as before #1094.
func TestSetPassOneUnmappedRunSendsTheListing(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	tool := running{Language: tr, t: tr, tests: []string{"test_add"}, limit: time.Minute}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	if got.Listing == nil || got.Mutants != nil {
		t.Errorf("listing %q, mutants %+v; want the listing alone", got.Listing, got.Mutants)
	}
}
