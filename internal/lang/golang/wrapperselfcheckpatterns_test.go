package golang

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The self-check on the unmutated file hands the wrapper each -run pattern
// as its own argument (#1292), so each runs as it will for the mutants.
func TestWrapperSelfCheckRunsEachPattern(t *testing.T) {
	root, _ := wrapperGo(t)
	args := filepath.Join(t.TempDir(), "args")
	argv := []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=1", "--todd-run=^(TestA)$ ^(TestCase)$/^(a)$", "./calc"}

	code, out := runWrapped(t, root, argv, `FAKE_TESTS=printf '%s\n' "$1" >> "`+args+`"`)

	b, _ := os.ReadFile(args)
	got := strings.Split(strings.TrimSpace(string(b)), "\n")
	want := []string{"-test.run=^(TestA)$", "-test.run=^(TestCase)$/^(a)$"}
	if code != 0 || !slices.Equal(got, want) {
		t.Errorf("mutagoRun exit %d, -test.run args %q; want 0 and %q\n%s", code, got, want, out)
	}
}
