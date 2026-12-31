package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// An extract in two production edits passes through broken code (#643):
// the call to the missing function is allowed amber, and adding the
// function is a refactor, judged against the last green, while no test
// file changed since it. With a test edit in between, the step back to
// green is amber-passes, as before.
func TestExtractThroughBrokenCode(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	call := "add() {\n\techo $(sum $1 $2)\n" // half-written: no closing brace yet
	extracted := call + "}\nsum() {\n\techo $(($1 + $2))\n}\n"
	for _, tc := range []struct {
		name  string
		test  string // the test file before the second edit; "" leaves it
		cause string // of the second edit
	}{
		{"tests the last green's", "", "refactor"},
		{"a test changed", tests + "test_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n", "amber-passes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": calc, "calc_test.toy": tests}
			root := fixture.Committed(t, files)
			r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, r); err != nil {
				t.Fatal(err)
			}
			conf := runner.LoadConfig()

			first := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc.toy", call)
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), call)
			if tc.test != "" {
				fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tc.test)
			}
			markSeen(t, git.Adapter{}, toy.Toy{}, root)
			second := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc.toy", extracted)

			if first.Verdict != "allow" || first.Cause != "amber" || second.Cause != tc.cause {
				t.Errorf("got %s %q, then %s %q (%s); want allow amber, then %q", first.Verdict, first.Cause, second.Verdict, second.Cause, second.Reason, tc.cause)
			}
		})
	}
}
