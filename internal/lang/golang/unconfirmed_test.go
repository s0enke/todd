package golang

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Unconfirmer = Go{}

// A mutant the tool errored on after todd's wrapper ran (it has a diff) is
// unconfirmed (#754): the wrapper timed it out, or failed. It is neither
// detected nor survived but listed for its rerun alone, even if every
// mutant errored: a hang in a small diff. One without a diff failed in the
// tool before any test ran (mutago under -cover, #809): an error naming it
// (Q101); a broken wrapper is mutagoRun's self-check's.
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
	if got, err := (Go{}).ParseUnconfirmed([]byte("{" + errored + "}")); err != nil || len(got) != 1 || got[0].ID != "u1" {
		t.Errorf("every mutant errored: ParseUnconfirmed = %+v, %v; want u1, no error", got, err)
	}
	failed := `{"killed": [{"id": "k1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 3}}], "errored": [{"id": "f1", "mutator": {"mutatorName": "statement/remove", "originalFilePath": "calc.go", "originalStartLine": 9}}]}`
	for read, parse := range map[string]func([]byte) ([]lang.Mutant, error){"ParseUnconfirmed": Go{}.ParseUnconfirmed, "ParseMutation": Go{}.ParseMutation, "ParseSurvivors": Go{}.ParseSurvivors} {
		if _, err := parse([]byte(failed)); err == nil || !strings.Contains(err.Error(), "calc.go:9 statement/remove") {
			t.Errorf("errored without a diff: %s error %v, want one naming calc.go:9 statement/remove", read, err)
		}
	}
	if got, err := (Go{}).ParseUnconfirmed([]byte(`{}`)); err != nil || len(got) != 0 {
		t.Errorf("no mutants: ParseUnconfirmed = %+v, %v; want none, no error", got, err)
	}
}
