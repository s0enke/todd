package check

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A check that ends before a start could save the tree does not mark the tree
// as seen: the next edit makes the start (#1700).
func TestCheckWithoutAStartLeavesTheTreeUnseen(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	wrong := tests + "test_own() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
	for _, tc := range []struct{ name, file, content, prefix, cause string }{
		{"a file that .toddignore hides", "hidden.toy", calc, "", "toddignore-hides-code"},
		{"the run of the start did not take place", "calc_test.toy", wrong, "false", "todd-error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
			root, port := vcstest.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests, ".toddignore": "hidden.toy\n"})
			stale, _ := base.Next(toy.Toy{}, base.Record{}, map[string]string{"calc.toy": calc + "\n", "calc_test.toy": tests}, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, stale); err != nil {
				t.Fatal(err)
			}
			c := runner.LoadConfig()
			if tc.prefix != "" {
				c.ExecPrefix = tc.prefix
			}

			first := Check(runwire.Broker, runwire.Kept, port, toy.Toy{}, c, root, tc.file, tc.content)
			next := Check(runwire.Broker, runwire.Kept, port, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", wrong)

			if first.Verdict != "deny" || first.Cause != tc.cause || first.Start != "" {
				t.Errorf("got %s %q with start %q (%s), want deny %q with no start", first.Verdict, first.Cause, first.Start, first.Reason, tc.cause)
			}
			if next.Verdict != "allow" || next.Cause != "red" || next.Start != "green" {
				t.Errorf("the next edit: got %s %q with start %q (%s), want allow \"red\" with start green", next.Verdict, next.Cause, next.Start, next.Reason)
			}
		})
	}
}
