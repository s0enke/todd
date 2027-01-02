package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// commentedTests is toy whose test_sub has its file's comment "# why" in its
// text, as Go's Tests has a test's comments.
type commentedTests struct{ toy.Toy }

func (k commentedTests) Tests(src []byte) (map[string]string, error) {
	tests, err := k.Toy.Tests(src)
	if strings.Contains(string(src), "# why\n") {
		tests["test_sub"] += "# why\n"
	}
	return tests, err
}

// A comment added in a test file since the last green changes no test
// (Q85, #1582): the judging of a production edit starts no pass one for it.
// A test weakened beside the comment is judged as before.
func TestChangedTestsSinceAsksTheDiffForTheTests(t *testing.T) {
	const commented = "test_sub() {\n\t# why\n"
	for _, c := range []struct {
		name, tests, cause string
		runs               bool
	}{
		{"a comment", strings.Replace(sinceTests, "test_sub() {\n", commented, 1), "refactor", false},
		{"a comment and a weakened test", strings.Replace(strings.Replace(sinceTests, "test_sub() {\n", commented, 1), "[ \"$(sub 3 2)\" = 1 ]", ":", 1), "test-weakened", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := sinceRoot(t)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), c.tests)
			conf := headConfig()
			heard := hear(&conf)

			got := ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, commentedTests{}, conf, root, "calc.toy", strings.Replace(sinceCalc, "$1 + $2", "$2 + $1", 1))

			if len(eventsOf[domainevent.ChangedTestsSinceJudged](heard)) == 0 {
				t.Fatal("heard no judging of the changed tests")
			}
			runs := eventsOf[domainevent.PassOneRunPlanned](heard)
			if ran := len(runs) > 0; got.Cause != c.cause || ran != c.runs {
				t.Errorf("got %+v and pass one runs %+v, want %s and a pass one run: %v", got, runs, c.cause, c.runs)
			}
		})
	}
}
