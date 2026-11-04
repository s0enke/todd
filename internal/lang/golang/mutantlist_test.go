package golang

import (
	"slices"
	"testing"
)

// MutantList is the mutation run of the same mutants, with `true` as each
// mutant's test (#223): no test runs and every mutant lands under killed
// (research/one-pass-poc.md). Same tool and config as Mutation, same
// functions and package; nothing to time.
func TestMutantListRunsNoTests(t *testing.T) {
	mutation, _ := Go{}.Mutation("calc", nil)
	tool := mutation[:4] // sh -c <mutagoRun> sh
	for _, c := range []struct {
		funcs []string
		want  []string
	}{
		{nil, append(slices.Clone(tool), "--exec=true", "./calc")},
		{[]string{"Add", "Sub"}, append(slices.Clone(tool), "--exec=true", "--match=^(Add|Sub)$", "./calc")},
	} {
		argv, report := Go{}.MutantList("calc", c.funcs)
		if !slices.Equal(argv, c.want) || report != "report.json" {
			t.Errorf("MutantList(calc, %v) = %q, %q; want %q, report.json", c.funcs, argv, report, c.want)
		}
	}
}

// The survivors in mutago's report are the escaped mutants and those on code
// no test ran, each with its file, line, mutator, diff and ID; killed ones
// are none. A report that does not read is an error.
func TestParseSurvivors(t *testing.T) {
	report := []byte(`{
"killed": [{"id": "k1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 3}, "diff": "-a\n+b\n"}],
"escaped": [{"id": "e1", "mutator": {"mutatorName": "conditional/negated", "originalFilePath": "calc.go", "originalStartLine": 7}, "diff": "-x\n+y\n"}],
"notCovered": [{"id": "n1", "mutator": {"mutatorName": "statement/remove", "originalFilePath": "sub/sub.go", "originalStartLine": 12}, "diff": "-z\n"}]
}`)
	got, err := Go{}.ParseSurvivors(report)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		file              string
		line              int
		mutator, diff, id string
	}{
		{"calc.go", 7, "conditional/negated", "-x\n+y\n", "e1"},
		{"sub/sub.go", 12, "statement/remove", "-z\n", "n1"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || g.File == w.file && g.Line == w.line && g.Mutator == w.mutator && g.Diff == w.diff && g.ID == w.id
		}
		if !found {
			t.Errorf("%+v missing from %+v", w, got)
		}
	}
	if _, err := (Go{}).ParseSurvivors([]byte(`{"escaped": [`)); err == nil {
		t.Error("truncated report: want an error")
	}
}

// A report that does not read is an error, not a run that killed nothing.
func TestParseMutationTruncated(t *testing.T) {
	if got, err := (Go{}).ParseMutation([]byte(`{"killed": [`)); err == nil {
		t.Errorf("truncated report: got %v, want an error", got)
	}
}
