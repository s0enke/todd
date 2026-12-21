package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// mapRuns sets an exec prefix that logs each coverage-map run, and returns
// the log's path.
func mapRuns(t *testing.T) string {
	log := filepath.Join(t.TempDir(), "maps.log")
	script := filepath.Join(t.TempDir(), "units.sh")
	fixture.WriteFile(t, script, toy.Toy{}.Units(0, nil).Argv[2])
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\n[ \"$3\" = \"$(cat "+script+")\" ] && echo map >> "+log+"\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODD_EXEC", prefix)
	return log
}

// A test edit on a clean tree whose dirty tests end amber builds no coverage
// map (#621): the verdict never reads it, and the map the next checks use is
// the last green's (#559). One that ends red still refreshes HEAD's map
// before its later runs read it.
func TestTestEditAmberBuildsNoMap(t *testing.T) {
	for _, tc := range []struct {
		name, edit string
		maps       bool
	}{
		{"amber", ". ./calc.toy\ntest_add() {\n\tif [ \"$(add 2 3)\" = 5 ]\n}\n", false},
		{"red", ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			log := mapRuns(t)
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
			})

			v := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, runner.ForEdit(runner.LoadConfig(), toy.Toy{}, root), root, "calc_test.toy", tc.edit)

			b, _ := os.ReadFile(log) // none: no map run
			if ran := strings.Contains(string(b), "map"); v.Verdict != "allow" || ran != tc.maps {
				t.Errorf("got %+v, map run %v; want an allow, map run %v", v, ran, tc.maps)
			}
		})
	}
}
