package golang

import (
	"slices"
	"testing"
	"time"
)

// TestsMutation runs mutago through its config script on funcs of dir,
// with only tests against each mutant, each stopped after limit: todd's
// limit, not mutago's timeout coefficient (#497).
func TestTestsMutationArgv(t *testing.T) {
	argv, report := Go{}.TestsMutation("calc", []string{"Add"}, []string{"TestAdd", "TestAddAgain"}, 30*time.Second)

	want := []string{"sh", "-c", mutagoRun, "sh", "--exec-timeout=30", "--test-flags=-run=^(TestAdd|TestAddAgain)$", "--match=^(Add)$", "./calc"}
	if !slices.Equal(argv, want) || report != "report.json" {
		t.Errorf("argv %q, report %q; want %q, report.json", argv, report, want)
	}
}
