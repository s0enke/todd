package runwire

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// A build that is killed at the test timeout gives no order, whatever it
// printed, and neither does a tree that cannot be copied (#2233).
func TestInitOrderOfABuildThatGivesNone(t *testing.T) {
	t.Parallel()
	killed := runner.ConfigFrom(nil)
	killed.After = toytest.FireNow // the limit fires at once (#1081)
	l := ordering{script: "echo dep; sleep 60"}
	l.log = filepath.Join(t.TempDir(), "log")

	order, done := runner.InitOrders(git.Adapter{}, l, l, killed, testrun.MapQ{Root: t.TempDir()})
	defer done()
	if got := order("."); got != nil {
		t.Errorf("got %v of a killed build, want none", got)
	}
	l.script = "echo dep"
	order, gone := runner.InitOrders(git.Adapter{}, l, l, runner.ConfigFrom(nil), testrun.MapQ{Root: filepath.Join(t.TempDir(), "gone")})
	defer gone()
	if got := order("."); got != nil {
		t.Errorf("got %v of a tree that is not there, want none", got)
	}
}

// A listing that exits 1 gives no hash of the imports, also if its output
// parses. One that printed nothing is an error of the run (ErrTestCommand).
func TestImportEdgesOfAListThatExitsOne(t *testing.T) {
	t.Parallel()
	for _, script := range []string{"echo x; exit 1", "exit 1"} {
		l := hashing{linking: linking{list: []string{"sh", "-c", script}}, hash: "1"}

		if edges, ok := runner.ImportEdges(l, l, runner.ConfigFrom(nil), t.TempDir()); edges != nil || ok {
			t.Errorf("%s: got %v, %v; want no hash of a list that failed", script, edges, ok)
		}
	}
}

// A listing that is killed at the test timeout gives no hash of the imports.
func TestImportEdgesOfAListKilledAtTheTimeout(t *testing.T) {
	t.Parallel()
	c := runner.ConfigFrom(nil)
	c.After = toytest.FireNow
	l := hashing{linking: linking{list: []string{"sleep", "60"}}, hash: "1"}

	if edges, ok := runner.ImportEdges(l, l, c, t.TempDir()); edges != nil || ok {
		t.Errorf("got %v, %v; want no hash of a list that failed", edges, ok)
	}
}
