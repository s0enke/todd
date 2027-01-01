package added

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// callsKnown is readsKnown that says what each test could call, as toy does.
type callsKnown struct{ readsKnown }

func (callsKnown) ParseTestCalls(dirs []string, stdout []byte) (map[string]map[string]map[lang.Function]bool, error) {
	return toy.Toy{}.ParseTestCalls(dirs, stdout)
}

// Of keys the answers of a package on the functions that its tests could call
// (#2069), on the tree before the edit: what only the edit links does not
// count.
func TestOfKeepsAnswersOverAChangeThatTheTestsCouldNotCall(t *testing.T) {
	const (
		lib   = "used() {\n\techo 5\n}\nunused() {\n\techo 2\n}\n"
		other = "one() {\n\techo 1\n}\n"
		old   = ". ./calc/calc.toy\n. ./lib/lib.toy\ntest_add() {\n\tadd\n}\n"
	)
	for _, tc := range []struct{ name, file, src, want string }{
		{"a function that no test could call", "lib/lib.toy", "used() {\n\techo 5\n}\nunused() {\n\techo 9\n}\n", "store hit functions"},
		{"a file that only the edit links", "other/other.toy", other + "x=1\n", "store hit functions"},
		{"a function that a test could call", "lib/lib.toy", "used() {\n\techo 5 # new\n}\nunused() {\n\techo 2\n}\n", "store miss functions"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc/calc.toy":      "add() {\n\tused\n}\n",
				"calc/calc_test.toy": old,
				"lib/lib.toy":        lib,
				"other/other.toy":    other,
			})
			c := runner.LoadConfig()
			c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
			add := func() {
				c.Outcomes = &runner.OutcomeCache{Lang: callsKnown{}, Root: root}
				if _, problem := Of(runwire.Broker, git.Adapter{}, callsKnown{}, c, root, "calc/calc_test.toy", ". ./other/other.toy\n"+old+"test_more() {\n\t[ \"$(add)\" = 5 ]\n}\n"); problem != "" {
					t.Fatal(problem)
				}
			}
			add()
			fixture.WriteFile(t, filepath.Join(root, tc.file), tc.src)
			add()

			if lines := passOneLines(t, c.Metrics); !slices.Equal(lines, []string{"store miss functions", tc.want}) {
				t.Errorf("lines %v, want a miss, then %s", lines, tc.want)
			}
		})
	}
}
