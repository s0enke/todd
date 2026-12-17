package golang

import (
	"encoding/json"
	"testing"
)

// Resolve judges a deferring helper's timed-out mutants by their rerun
// alone, as it does the errored ones (#1427): none stays listed as timed out.
func TestResolveTimedOut(t *testing.T) {
	report := []byte(`{
"killed": [],
"timedOut": [
 {"id": "t1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 5}},
 {"id": "t2", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 6}}
]}`)
	reruns := map[string][]byte{
		"t1": []byte(`{"killed": [{"id": "t1"}]}`),
		"t2": []byte(`{"escaped": [{"id": "t2"}]}`),
	}

	got, err := Go{}.Resolve(report, reruns)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Killed, Escaped, TimedOut []entry }
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Killed) != 1 || doc.Killed[0].ID != "t1" || len(doc.Escaped) != 1 || doc.Escaped[0].ID != "t2" || doc.TimedOut != nil {
		t.Errorf("Resolve = %s; want t1 killed, t2 escaped, none timed out", got)
	}
}
