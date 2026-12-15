package golang

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The wrapper takes one -run pattern per go test call after the package dir
// (#1292) and runs the test binary once with each: the mutant is detected
// when any of them fails, here only the second.
func TestWrapperRunsEachPattern(t *testing.T) {
	root, _ := wrapperGo(t)
	argv, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, time.Second)
	if code, out := runWrapped(t, root, argv); code != 0 {
		t.Fatalf("mutagoRun: exit %d\n%s", code, out)
	}
	args := filepath.Join(t.TempDir(), "args")
	wrapper := []string{"sh", ".todd-exec.sh", "1", "./calc", "^(TestA)$", "^(TestCase)$/^(a)$"}

	code, out := runWrapped(t, root, wrapper,
		"MUTATE_ORIGINAL=calc/calc.go",
		"MUTATE_CHANGED="+filepath.Join(root, "calc/mutant"),
		`FAKE_TESTS=printf '%s\n' "$1" >> "`+args+`"; [ "$1" != '-test.run=^(TestCase)$/^(a)$' ]`)

	b, _ := os.ReadFile(args)
	got := strings.Fields(string(b))
	want := []string{"-test.run=^(TestA)$", "-test.run=^(TestCase)$/^(a)$"}
	if code != 0 || !slices.Equal(got, want) {
		t.Errorf("wrapper exit %d, -test.run args %q; want 0 and %q\n%s", code, got, want, out)
	}
}
