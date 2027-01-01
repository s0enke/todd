package main

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// reportWrites keeps each write apart; with err set, every write fails.
type reportWrites struct {
	got []string
	err error
}

func (w *reportWrites) Write(p []byte) (int, error) {
	w.got = append(w.got, string(p))
	return len(p), w.err
}

// The report is one stream event of the kind report (#1812): one line in one
// write call, a JSON object whose one key holds the whole report.
func TestWriteReport(t *testing.T) {
	w := &reportWrites{}
	rep := report{Killed: []entry{raw(`{"ID":"a","Diff":"x\ny"}`)}, Reruns: 2}

	writeReport(w, rep, func(problem string) { t.Errorf("failed with %q", problem) })

	if len(w.got) != 1 || strings.Index(w.got[0], "\n") != len(w.got[0])-1 {
		t.Fatalf("writes %q, want one whole line", w.got)
	}
	var event map[string]report
	if err := json.Unmarshal([]byte(w.got[0]), &event); err != nil {
		t.Fatal(err)
	}
	if want := map[string]report{"report": rep}; !reflect.DeepEqual(event, want) {
		t.Errorf("event %+v, want %+v", event, want)
	}
}

// A report that cannot be written ends the helper with a problem (#1812), as
// each stream event does.
func TestWriteReportFails(t *testing.T) {
	var problems []string

	writeReport(&reportWrites{err: errors.New("disk full")}, report{}, func(problem string) { problems = append(problems, problem) })

	if !slices.Equal(problems, []string{"todd: could not write a stream event: disk full"}) {
		t.Errorf("problems %q, want the one of the failed write", problems)
	}
}
