package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// fullMapRuns sets an exec prefix that logs each coverage-map run, "full"
// for every test and "partial" for some, and returns the log's path.
func fullMapRuns(t *testing.T) string {
	log := filepath.Join(t.TempDir(), "maps.log")
	script := filepath.Join(t.TempDir(), "units.sh")
	fixture.WriteFile(t, script, toy.Toy{}.Units(0, nil).Argv[2])
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\nif [ \"$3\" = \"$(cat "+script+")\" ]; then\n\tif [ $# = 4 ]; then echo full; else echo partial; fi >> "+log+"\nfi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODD_EXEC", prefix)
	return log
}

// A test-only checkpoint builds the full map of its base once (#562,
// #535's cause): the tests since the base are judged against the map the
// checkpoint built of it, not one built again in another copy of the base.
func TestTestOnlyCheckpointMapsOnce(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	log := fullMapRuns(t)
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n")

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	b, _ := os.ReadFile(log)
	if n := strings.Count(string(b), "full\n"); v.Verdict != "allow" || n != 1 {
		t.Errorf("got %+v, map runs %q; want an allow, 1 full map run", v, b)
	}
}
