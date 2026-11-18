package golang

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant the tool errored on was neither killed nor survived: both reads
// of the report fail on it, naming it, so a gate fails closed (Q101). A
// skipped mutant, one that does not compile, stays out.
func TestParseFailsOnErroredMutants(t *testing.T) {
	errored := `{"killed": [], "escaped": [], "errored": [{"mutator": {"mutatorName": "numbers/incrementer", "originalFilePath": "calc.go", "originalStartLine": 6}}]}`
	skipped := `{"killed": [], "escaped": [], "skipped": [{"mutator": {"mutatorName": "statement/remove", "originalFilePath": "calc.go", "originalStartLine": 7}}]}`
	for name, parse := range map[string]func([]byte) ([]lang.Mutant, error){"ParseMutation": Go{}.ParseMutation, "ParseSurvivors": Go{}.ParseSurvivors} {
		if _, err := parse([]byte(errored)); err == nil || !strings.Contains(err.Error(), "calc.go:6 numbers/incrementer") {
			t.Errorf("%s(errored): error %v, want one naming calc.go:6 numbers/incrementer", name, err)
		}
		if got, err := parse([]byte(skipped)); err != nil || len(got) != 0 {
			t.Errorf("%s(skipped) = %v, %v; want none, no error", name, got, err)
		}
	}
}
