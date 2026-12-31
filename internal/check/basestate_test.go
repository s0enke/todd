package check

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// buggyBase is toy whose test runs only read calc.toy: each fails if it
// holds $1 - $2, the base's bug, and passes otherwise.
type buggyBase struct{ toy.Toy }

const buggyRun = `a=pass; grep -qF '$1 - $2' calc.toy && a=fail; echo "$a test_add"`

func (buggyBase) NamedTestsCommand(time.Duration, []string) []string {
	return []string{"sh", "-c", buggyRun}
}

func (buggyBase) TestCommand(time.Duration) []string { return []string{"sh", "-c", buggyRun} }

func (buggyBase) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sh", "-c", buggyRun}
}

// The change since the base counts as from green (Q75) when no test
// changed, though the base was red, or when the changed tests pass on the
// base's production code; else as from red.
func TestBaseState(t *testing.T) {
	zero := toyTreeTest + "test_add_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n"
	for _, c := range []struct {
		name      string
		base, now string // calc.toy's body
		test      string // calc_test.toy now
		want      lang.Result
	}{
		{"no test changed", "$1 - $2", "$1 + $2", toyTreeTest, lang.Green},
		{"a changed test passes on the base", "$1 + $2", "$2 + $1", zero, lang.Green},
		{"a changed test fails on the base", "$1 - $2", "$1 + $2", zero, lang.Red},
	} {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd(c.base), "calc_test.toy": toyTreeTest})
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), toyTreeAdd(c.now))
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), c.test)
		cfg := runner.LoadConfig()
		cfg.Base, cfg.TestTimeout = "HEAD", 10*time.Second

		if got, problem := baseState(runwire.Kept, git.Adapter{}, buggyBase{}, cfg, root); got.Result != c.want || problem != "" {
			t.Errorf("%s: got %v and the problem %q, want %v", c.name, got.Result, problem, c.want)
		}
	}
}
