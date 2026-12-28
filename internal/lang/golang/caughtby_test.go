package golang

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.CatchNamer = Go{}

// The pass-one helper's report names the test that caught each mutant, by the
// mutant's ID (#2134). A report of the mutation tool itself, or one that does
// not read, names none.
func TestCaughtBy(t *testing.T) {
	for report, want := range map[string]map[string]string{
		`{"killed":[{"ID":"a"},{"ID":"b"}],"caughtBy":{"a":"TestA"}}`: {"a": "TestA"},
		`{"killed":[{"ID":"a"}]}`:                                     {},
		`no report`:                                                   {},
	} {
		if got := (Go{}).CaughtBy([]byte(report)); !maps.Equal(got, want) {
			t.Errorf("%s: caught by %v, want %v", report, got, want)
		}
	}
}

// The report of a run cut off at TODD_MUTATION_TIMEOUT names the tests too
// (#2134), from the verdict lines that have one.
func TestCutReportNamesTheTests(t *testing.T) {
	file := `{"verdict":"killed","entry":{"ID":"a"},"test":"TestA"}` + "\n" +
		`{"verdict":"killed","entry":{"ID":"b"}}` + "\n" +
		`{"verdict":"escaped","entry":{"ID":"c"}}` + "\n" +
		`{"verdict":"killed","entry":{"ID":"d"},"test":"Te`

	got := (Go{}).CaughtBy(passOne{}.CutReport([]byte(file)))

	if !maps.Equal(got, map[string]string{"a": "TestA"}) {
		t.Errorf("caught by %v, want a by TestA", got)
	}
}

// The reruns' verdicts leave the names in the report as they are (#2134).
func TestResolveKeepsCaughtBy(t *testing.T) {
	report := `{"killed":[{"ID":"a"}],"errored":[{"ID":"b"}],"caughtBy":{"a":"TestA"}}`

	resolved, err := (Go{}).Resolve([]byte(report), map[string][]byte{"b": []byte(`{"killed":[{"ID":"b"}]}`)})

	if got := (Go{}).CaughtBy(resolved); err != nil || !maps.Equal(got, map[string]string{"a": "TestA"}) {
		t.Errorf("caught by %v (%v), want a by TestA", got, err)
	}
}
