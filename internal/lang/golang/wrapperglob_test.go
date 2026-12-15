package golang

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A -run pattern reaches the test binary as written, also when it reads as
// a glob that matches a file (#1292): here [c]alc matches the dir calc.
func TestWrapperDoesNotGlobThePatterns(t *testing.T) {
	root, _ := wrapperGo(t)
	args := filepath.Join(t.TempDir(), "args")
	argv := []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=1", "--todd-run=[c]alc", "./calc"}

	code, out := runWrapped(t, root, argv, `FAKE_TESTS=printf '%s\n' "$1" >> "`+args+`"`)

	b, _ := os.ReadFile(args)
	if got, want := strings.TrimSpace(string(b)), "-test.run=[c]alc"; code != 0 || got != want {
		t.Errorf("mutagoRun exit %d, -test.run arg %q; want 0 and %q\n%s", code, got, want, out)
	}
}
