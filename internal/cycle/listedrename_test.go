package cycle

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// Listed names both paths of a staged rename (roborev 489): git's rename
// detection would name only the new one, and the old file's deletion would
// go unseen (#1222).
func TestRevListedRename(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"a_test.toy": "test_a() {\n\ttrue\n}\n"})
	if out, err := exec.Command("git", "-C", dir, "mv", "a_test.toy", "c_test.toy").CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}

	names, ok := Rev("HEAD").Listed(toddignore.VCS, dir)
	slices.Sort(names)

	if !ok || !slices.Equal(names, []string{"a_test.toy", "c_test.toy"}) {
		t.Errorf("got %v, %v; want [a_test.toy c_test.toy], true", names, ok)
	}
}
