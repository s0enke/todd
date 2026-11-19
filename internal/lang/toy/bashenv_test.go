package toy

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// BASH_ENV is the coverage map's alone (#783): a plain test run, outside
// tracing, starts its bash children without it.
func TestTestRunHasNoBashEnv(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "env_test.toy"), "test_env() {\n\t[ \"$(bash -c 'echo ${BASH_ENV-unset}')\" = unset ]\n}\n")
	argv := Toy{}.NamedTestsCommand(0, []string{"test_env"})
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	out, _ := cmd.Output()

	if r, cause := (Toy{}).Parse(out); r != lang.Green {
		t.Errorf("got %v %q (%s), want green: the test saw BASH_ENV", r, cause, out)
	}
}
