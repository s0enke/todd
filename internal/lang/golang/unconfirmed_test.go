package golang

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Unconfirmer = Go{}

// A mutant the tool errored on beside mutants it judged is unconfirmed
// (#754): todd's wrapper timed it out, or the tool failed on it. It is
// neither detected nor survived but listed for its rerun alone. A report
// whose every mutant errored is still an error naming them (Q101): a broken
// wrapper must not rerun the whole run.
func TestParseUnconfirmed(t *testing.T) {
	errored := `"errored": [{"id": "u1", "mutator": {"mutatorName": "numbers/incrementer", "originalFilePath": "calc.go", "originalStartLine": 6}, "diff": "-a\n+b\n"}]`
	for name, judged := range map[string]string{
		"killed":     `"killed": [{"id": "k1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 3}}]`,
		"escaped":    `"escaped": [{"id": "e1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 3}}]`,
		"notCovered": `"notCovered": [{"id": "n1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 3}}]`,
	} {
		report := []byte("{" + judged + ", " + errored + "}")

		got, err := Go{}.ParseUnconfirmed(report)

		want := []lang.Mutant{{File: "calc.go", Line: 6, Mutator: "numbers/incrementer", Diff: "-a\n+b\n", ID: "u1"}}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s beside it: ParseUnconfirmed = %+v, %v; want %+v", name, got, err, want)
		}
		for read, parse := range map[string]func([]byte) ([]lang.Mutant, error){"ParseMutation": Go{}.ParseMutation, "ParseSurvivors": Go{}.ParseSurvivors} {
			ms, err := parse(report)
			if err != nil || slices.ContainsFunc(ms, func(m lang.Mutant) bool { return m.ID == "u1" }) {
				t.Errorf("%s beside it: %s = %+v, %v; want no error, without u1", name, read, ms, err)
			}
		}
	}
	if _, err := (Go{}).ParseUnconfirmed([]byte("{" + errored + "}")); err == nil || !strings.Contains(err.Error(), "calc.go:6 numbers/incrementer") {
		t.Errorf("every mutant errored: error %v, want one naming calc.go:6 numbers/incrementer", err)
	}
	if got, err := (Go{}).ParseUnconfirmed([]byte(`{}`)); err != nil || len(got) != 0 {
		t.Errorf("no mutants: ParseUnconfirmed = %+v, %v; want none, no error", got, err)
	}
}
