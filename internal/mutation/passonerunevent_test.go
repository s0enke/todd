package mutation

import (
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// plannedRuns are the PassOneRunPlanned events that heard has. The wall time
// of a preamble is another one in each run, so it is checked and set to 0.
func plannedRuns(t *testing.T, heard *domaineventtest.Memory) []domainevent.PassOneRunPlanned {
	t.Helper()
	var out []domainevent.PassOneRunPlanned
	for _, e := range heard.Events() {
		run, ok := e.(domainevent.PassOneRunPlanned)
		if !ok {
			continue
		}
		if p := run.Preamble; p != nil {
			if p.Took <= 0 {
				t.Errorf("the preamble took %v, want more than 0: a run takes time", p.Took)
			}
			run.Preamble = &domainevent.PreambleTimes{Timed: p.Timed, Own: p.Own}
		}
		out = append(out, run)
	}
	return out
}

// A wrapper run emits its plan (#1879): how many shards it has, how many of
// them have a stored report, and the times of the preamble. The preamble runs
// only if a shard runs.
func TestSetByEmitsThePlanOfAWrapperRun(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	l := timesApartPreparing{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}}
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir(), Exec: runner.Exec{Events: &heard}}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	s := plainSelection(funcsRun{runs: filepath.Join(dir, "runs")}, c, root)

	for _, funcs := range [][]string{{"A"}, {"A", "B"}, {"A", "B"}} {
		if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, s, c, parseStatus("e"), root, ".", nil, funcs); problem != "" {
			t.Fatal(problem)
		}
	}

	n := min(runtime.GOMAXPROCS(0), 2) // the shards of A and B: with two, the one of A is stored
	times := &domainevent.PreambleTimes{Timed: 7 * time.Millisecond, Own: 50 * time.Millisecond}
	want := []domainevent.PassOneRunPlanned{
		{Package: ".", Shards: 1, Path: "wrapper", Preamble: times},
		{Package: ".", Shards: n, Stored: n - 1, Path: "wrapper", Preamble: times},
		{Package: ".", Shards: n, Stored: n, Path: "wrapper"},
	}
	if got := plannedRuns(t, &heard); !reflect.DeepEqual(got, want) {
		t.Errorf("events %+v, want %+v", got, want)
	}
}

// A run of the pass-one helper is one shard without a preamble. Its stored
// report has the path wrapper, as in the line before #1879.
func TestSetByEmitsThePlanOfAHelperRun(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir(), Exec: runner.Exec{Events: &heard}}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

	for _, funcs := range [][]string{nil, {"A"}, {"A"}} {
		if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, funcs); problem != "" {
			t.Fatal(problem)
		}
	}

	want := []domainevent.PassOneRunPlanned{
		{Package: ".", Shards: 1, Whole: true, Path: "helper"},
		{Package: ".", Shards: 1, Path: "helper"},
		{Package: ".", Shards: 1, Stored: 1, Path: "wrapper"},
	}
	if got := plannedRuns(t, &heard); !reflect.DeepEqual(got, want) {
		t.Errorf("events %+v, want %+v", got, want)
	}
}

// A wrapper run in place of the helper says why the helper did not run
// (#1791).
func TestSetByAskingEmitsWhyTheWrapperRan(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var runs []lang.PassOneRun
	l := newFallingBack(t.TempDir(), &runs)
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Exec: runner.Exec{Events: &heard}}
	port := &testruntest.Maps{A: testrun.MapA{Problem: "exit 1"}}

	if _, problem := setByAsking(nil, port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, nil); problem != "" {
		t.Fatal(problem)
	}

	want := []domainevent.PassOneRunPlanned{{
		Package: ".", Shards: 1, Whole: true, Path: "wrapper",
		Preamble:    &domainevent.PreambleTimes{Timed: 7 * time.Millisecond, Own: 7 * time.Millisecond},
		PreambleWhy: "no map: exit 1",
	}}
	if got := plannedRuns(t, &heard); !reflect.DeepEqual(got, want) {
		t.Errorf("events %+v, want %+v", got, want)
	}
}

// A listing of the mutants is one shard with the path listing. It runs no
// test, so it has no preamble.
func TestListEmitsThePlanOfAListing(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	l := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, Exec: runner.Exec{Events: &heard}}

	if _, problem := List(git.Adapter{}, l, c, root, nil, ".", nil); problem != "" {
		t.Fatal(problem)
	}

	want := []domainevent.PassOneRunPlanned{{Package: ".", Shards: 1, Whole: true, Path: "listing"}}
	if got := plannedRuns(t, &heard); !reflect.DeepEqual(got, want) {
		t.Errorf("events %+v, want %+v", got, want)
	}
}

// The check of a package without tests (#2130) is one shard with the path
// listing, and its second run takes the stored report.
func TestPassOneEmitsThePlanOfACheck(t *testing.T) {
	root := checkingRoot(t)
	var runs []lang.PassOneRun
	l := checking{runs: &runs}
	var heard domaineventtest.Memory
	c := checkingConfig(t, l, root)
	c.Events = &heard
	s := BoundSelection(testruntest.MapOf(testlessCov()), l, c, root, nil, SelectionFacts{})

	for _, funcs := range [][]string{{"add"}, {"add"}, nil} {
		if _, told, problem := setByCheck(git.Adapter{}, l, l, s, c, root, "calc", map[string]string{}, funcs); !told || problem != "" {
			t.Fatalf("told %v, problem %q; want told and none", told, problem)
		}
	}

	want := []domainevent.PassOneRunPlanned{
		{Package: "calc", Shards: 1, Path: "listing"},
		{Package: "calc", Shards: 1, Stored: 1, Path: "listing"},
		{Package: "calc", Shards: 1, Stored: 1, Whole: true, Path: "listing"}, // the listing of the fake is the same for all functions
	}
	if got := plannedRuns(t, &heard); !reflect.DeepEqual(got, want) {
		t.Errorf("events %+v, want %+v", got, want)
	}
}

// A progress event of the helper arrives with all its keys, also those that
// todd does not know (#1879).
func TestReportEmitsEachKeyOfAProgressEvent(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, Exec: runner.Exec{Events: &heard}}
	script := `echo '{"progress":{"event":"start","mutants":3,"new key":{"a":[true]}}}'
printf done > report`

	if _, problem := Report(git.Adapter{}, toy.Toy{}, streaming{scripted{script: script}}, c, root, "calc", nil, nil); problem != "" {
		t.Fatal(problem)
	}

	var got []domainevent.PassOneProgressed
	for _, e := range heard.Events() {
		if p, ok := e.(domainevent.PassOneProgressed); ok {
			got = append(got, p)
		}
	}
	want := []domainevent.PassOneProgressed{{Package: "calc", Fields: map[string]any{
		"event": "start", "mutants": 3.0, "new key": map[string]any{"a": []any{true}},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events %+v, want %+v", got, want)
	}
}
