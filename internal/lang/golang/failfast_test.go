package golang

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Pass one asks only whether any test detects a mutant, so a mutant's run
// stops at its first failing test (Q80, #995): the wrapper gives the test
// binary -test.failfast.
func TestWrapperStopsAtFirstFailure(t *testing.T) {
	root, _ := wrapperGo(t)
	argv, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, time.Second)
	if code, out := runWrapped(t, root, argv); code != 0 {
		t.Fatalf("mutagoRun: exit %d\n%s", code, out)
	}
	args := filepath.Join(t.TempDir(), "args")
	wrapper := []string{"sh", ".todd-exec.sh", "1", "./calc", "^(TestAdd)$"}

	code, out := runWrapped(t, root, wrapper,
		"MUTATE_ORIGINAL=calc/calc.go",
		"MUTATE_CHANGED="+filepath.Join(root, "calc/mutant"),
		`FAKE_TESTS=printf '%s\n' "$@" > "`+args+`"; exit 1`)

	b, _ := os.ReadFile(args)
	if got := strings.Fields(string(b)); code != 0 || !slices.Contains(got, "-test.failfast") {
		t.Errorf("wrapper exit %d, test binary args %q; want 0 and -test.failfast\n%s", code, got, out)
	}
}
