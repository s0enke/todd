package lang

import (
	"encoding/json"
	"testing"
)

// The outcome store keeps a result as its JSON number, and its key holds no
// todd version (Q74, Q88): a later todd must read an old entry as the result
// it was, and 0 as none (#2021). The numbers are literal: they are in the
// stores of earlier versions.
func TestStoredResultKeepsItsMeaning(t *testing.T) {
	for stored, want := range map[string]string{"0": "", "1": "green", "2": "red", "3": "amber"} {
		var r Result
		if err := json.Unmarshal([]byte(stored), &r); err != nil {
			t.Fatal(err)
		}
		if got := r.String(); got != want {
			t.Errorf("stored result %s reads as %q, want %q", stored, got, want)
		}
	}
}
