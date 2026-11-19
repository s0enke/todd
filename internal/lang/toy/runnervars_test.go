package toy

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A test sees none of the runner's own names (#836): the shell variables
// it keeps (d, p, f, t, s, r, dirs, recs) are unset for the test, and the
// test file gets no arguments, also from a run of named tests.
func TestRunKeepsItsNamesFromTests(t *testing.T) {
	const test = "test_sees_no_runner_names"
	for name, argv := range map[string][]string{
		"every test": Toy{}.TestCommand(time.Minute),
		"named":      Toy{}.NamedTestsCommand(time.Minute, []string{test}),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "seen_args=\"$*\"\n"+test+"() {\n\t[ -z \"$d$p$f$t$s$r$dirs$recs$seen_args\" ]\n}\n")
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			stdout, err := cmd.Output()

			if want := "pass " + test + "\n"; err != nil || string(stdout) != want {
				t.Errorf("stdout %q (%v), want %q", stdout, err, want)
			}
		})
	}
}
