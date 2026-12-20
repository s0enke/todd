package golang

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// scriptNames are the variables parallelCalls sets.
var scriptNames = []string{"d", "root", "n", "lane", "st", "i"}

// A test started through the units command sees no variable that the
// command's script sets (#1637): the guard must not change the environment
// of a project's tests. The fake go prints each of the script's variables
// that reaches it. The script starts without them, as a guard that sets
// them itself may run this test.
func TestUnitsCommandSetsNoVariableOfTheTests(t *testing.T) {
	t.Parallel()
	argv := Go{}.UnitsCommand(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/p", Test: "TestA"},
		{Package: "example.com/root", Test: "TestB"},
	})
	bin := t.TempDir()
	for name, src := range map[string]string{
		"go": "#!/bin/sh\n[ \"$1\" = list ] && { echo example.com/root; exit 0; }\n" +
			"for v in " + strings.Join(scriptNames, " ") + "; do eval \"[ -z \\\"\\${$v+x}\\\" ]\" || echo \"$v\"; done\n",
		"nproc": "#!/bin/sh\necho 4\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(src), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var env []string
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !slices.Contains(scriptNames, k) && k != "PATH" {
			env = append(env, kv)
		}
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(env, "PATH="+bin+":"+os.Getenv("PATH"))

	out, err := cmd.Output()

	if err != nil || string(out) != "" {
		t.Errorf("got %q, %v; want no variable of the script in the tests' environment", out, err)
	}
}
