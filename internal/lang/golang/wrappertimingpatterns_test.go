package golang

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Without todd's limit, the unmutated tests are timed once per -run pattern
// (#1292): one run of "p1 p2" would match no test, and a limit near 0 would
// time out the mutants' runs, which count as detected on a second timeout.
func TestWrapperTimesEachPattern(t *testing.T) {
	root, _ := wrapperGo(t)
	args := filepath.Join(t.TempDir(), "args")
	argv := []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=0", "--todd-run=^(TestA)$ ^(TestCase)$/^(a)$", "--todd-prepare", "./calc"}

	code, out := runWrapped(t, root, argv, `FAKE_TESTS=printf '%s\n' "$1" >> "`+args+`"`)

	b, _ := os.ReadFile(args)
	got := strings.Split(strings.TrimSpace(string(b)), "\n")
	want := []string{"-test.run=^(TestA)$", "-test.run=^(TestCase)$/^(a)$"}
	if code != 0 || len(got) < 2 || !slices.Equal(got[:2], want) {
		t.Errorf("mutagoRun exit %d, -test.run args %q; want 0 and the timing's runs %q first\n%s", code, got, want, out)
	}
}
