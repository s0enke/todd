package golang

import (
	"bytes"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.MutantReader = Go{}

// The pass-one helper's report says what the runs of each mutant read, by the
// mutant's ID (#2068). A mutant without a record is absent: the report of an
// older helper, of the mutation tool itself or of a run that was cut off has
// none for any, which is not a record of nothing. Nor is a null, a record that
// may have every file, or a report that does not read.
func TestMutantReads(t *testing.T) {
	for report, want := range map[string]map[string]*lang.Reads{
		`{"killed":[{"ID":"a"},{"ID":"b"},{"ID":"c"}],"reads":{"a":{"Files":["f"],"Dirs":["d"],"Stats":["s"],"Programs":["/p"]},"b":{}}}`: {
			"a": {Files: []string{"f"}, Dirs: []string{"d"}, Stats: []string{"s"}, Programs: []string{"/p"}},
			"b": {},
		},
		`{"killed":[{"ID":"a"}]}`: {},
		`{"killed":[{"ID":"a"},{"ID":"b"}],"reads":{"a":null,"b":{"All":true}}}`: {},
		`{"reads":{"a":{},"b":{"Files":1}}}`:                                     {},
		`no report`:                                                              {},
		string(passOne{}.CutReport([]byte(`{"verdict":"killed","entry":{"ID":"a"},"test":"TestA"}` + "\n"))): {},
	} {
		got := (Go{}).MutantReads([]byte(report))
		if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: read %+v, want %+v", report, got, want)
		}
	}
}

// The reruns' verdicts leave the records in the report as they are (#2068),
// and give the mutant that ran again none: the rerun's own record leaves out
// what the first run read.
func TestResolveKeepsReads(t *testing.T) {
	report := `{"killed":[{"ID":"a"}],"errored":[{"ID":"b"}],"reads":{"a":{"Files":["f"]}}}`

	resolved, err := (Go{}).Resolve([]byte(report), map[string][]byte{"b": []byte(`{"killed":[{"ID":"b"}],"reads":{"b":{"Files":["g"]}}}`)})

	want := map[string]*lang.Reads{"a": {Files: []string{"f"}}}
	if got := (Go{}).MutantReads(resolved); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v (%v), want a alone", got, err)
	}
}

// MutationFiles ships the helper's source for the records beside the others,
// and the units helper in a folder of its own, as it is a program of its own
// (#2068). The run compiles the first with the others.
func TestPassOneFilesReadLog(t *testing.T) {
	p := Go{}.PassOneFor(lang.PassOneRun{}).(passOne)
	argv, _ := p.Mutation("calc", nil)
	files := p.MutationFiles("calc", nil)

	if len(passOneReadLog) == 0 || !bytes.Equal(files[".todd-passone/readlog.go"], passOneReadLog) {
		t.Error("readlog.go is not the embedded helper source")
	}
	if !bytes.Equal(files[".todd-passone/units/main.go"], unitsSrc) {
		t.Error("units/main.go is not the embedded units helper")
	}
	if !slices.Contains(argv, "./.todd-passone/readlog.go") || slices.Contains(argv, "./.todd-passone/units/main.go") {
		t.Errorf("argv %q; want readlog.go in it and the units helper not", argv)
	}
}
