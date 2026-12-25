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
// command's script sets (#1637): the script exports none of them. The fake
// go prints each of the script's variables that reaches it. The script
// starts without them, as a guard that sets them itself may run this test.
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

// A test started through a units command sees the project's value of a
// variable that the environment exports (#1654), also under a short name a
// script could take for itself. The fake go prints the value of each.
func TestUnitsCommandsKeepTheProjectsVariables(t *testing.T) {
	t.Parallel()
	limit := func([]lang.Unit) time.Duration { return time.Minute }
	units := []lang.Unit{{Package: "example.com/p", Test: "TestA"}}
	for name, argv := range map[string][]string{
		"units":         Go{}.UnitsCommand(limit, units),
		"first failure": Go{}.FirstFailureCommand(limit, units),
		"first pass":    Go{}.FirstPassCommand(limit, units, nil),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bin := t.TempDir()
			for tool, src := range map[string]string{
				"go": "#!/bin/sh\n[ \"$1\" = list ] && { echo example.com/root; exit 0; }\n" +
					"echo \"$d $root $n $lane $st $i\"\n",
				"nproc": "#!/bin/sh\necho 4\n",
			} {
				if err := os.WriteFile(filepath.Join(bin, tool), []byte(src), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"),
				"d=my-d", "root=my-root", "n=my-n", "lane=my-lane", "st=my-st", "i=my-i")

			out, err := cmd.Output()

			if want := "my-d my-root my-n my-lane my-st my-i\n"; err != nil || string(out) != want {
				t.Errorf("got %q, %v; want the project's values %q", out, err, want)
			}
		})
	}
}

// No variable with the scripts' prefix reaches a test started through a
// units command (#1654). The fake go prints the name of each one it gets.
// The script starts without any, as a guard that sets them itself may run
// this test.
func TestUnitsCommandsExportNoVariableOfTheirPrefix(t *testing.T) {
	t.Parallel()
	limit := func([]lang.Unit) time.Duration { return time.Minute }
	units := []lang.Unit{{Package: "example.com/p", Test: "TestA"}}
	for name, argv := range map[string][]string{
		"units":         Go{}.UnitsCommand(limit, units),
		"first failure": Go{}.FirstFailureCommand(limit, units),
		"first pass":    Go{}.FirstPassCommand(limit, units, nil),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bin := t.TempDir()
			for tool, src := range map[string]string{
				"go": "#!/bin/sh\n[ \"$1\" = list ] && { echo example.com/root; exit 0; }\n" +
					"awk 'BEGIN { for (k in ENVIRON) if (k ~ /^todd_/) print k }'\n",
				"nproc": "#!/bin/sh\necho 4\n",
			} {
				if err := os.WriteFile(filepath.Join(bin, tool), []byte(src), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			env := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "todd_") })
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Env = append(env, "PATH="+bin+":"+os.Getenv("PATH"))

			out, err := cmd.Output()

			if err != nil || string(out) != "" {
				t.Errorf("got %q, %v; want no todd_ variable in the tests' environment", out, err)
			}
		})
	}
}
