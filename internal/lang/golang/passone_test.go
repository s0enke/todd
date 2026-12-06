package golang

import (
	"slices"
	"testing"
)

// PassOne's mutator runs todd's embedded helper from the shadow root and reads
// the report the helper writes there (#1090).
func TestPassOneMutation(t *testing.T) {
	argv, report := Go{}.PassOne(nil, 0, "", nil, false).Mutation("calc", nil)

	wantArgv := []string{"go", "run", "./.todd-passone/main.go"}
	if !slices.Equal(argv, wantArgv) || report != ".todd-passone/report.json" {
		t.Errorf("Mutation = %v, %q; want %v, %q", argv, report, wantArgv, ".todd-passone/report.json")
	}
}
