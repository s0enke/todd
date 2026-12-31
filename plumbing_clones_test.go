package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// What a check of one clone stored answers the same check in another clone
// and in a worktree of the repository (#2079): no test and no mutant runs
// there again, and the verdict is the one with an empty store. A copy still
// builds its own coverage map, as maps are per clone: that run is not logged.
func TestAnotherCopyOfTheRepositoryRunsNothingThatIsStored(t *testing.T) {
	t.Parallel()
	first := toyFixture(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyCalcTest})
	copies := t.TempDir()
	clone, worktree, fresh := filepath.Join(copies, "clone"), filepath.Join(copies, "worktree"), filepath.Join(copies, "fresh")
	git(t, copies, "clone", "-q", first, clone)
	git(t, copies, "clone", "-q", first, fresh)
	git(t, first, "worktree", "add", "-q", "--detach", worktree)

	log := filepath.Join(t.TempDir(), "runs.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, `#!/bin/sh
case "$3" in
toy_trace=1*) ;; # the coverage map's run
*toy_recs=*) [ $# = 5 ] && [ -z "$5" ] || echo "tests: ${5-all} $6" >> `+log+` ;; # one empty name: the packages only build
*) [ "$7" = .todd-toy-mutation ] && [ "$5" != "echo 'panic list'" ] && echo "mutants: $6" >> `+log+` ;;
esac
exec "$@"
`)
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	// judge checks the edit in root with the store cache: its verdict, and
	// the runs of tests and mutants it took.
	judge := func(root, cache string) (verdict, runs string) {
		t.Helper()
		t.Cleanup(func() { cachedir.Drop(root) }) // the map is in the user's cache: a parallel test cannot set HOME
		if err := os.RemoveAll(log); err != nil {
			t.Fatal(err)
		}
		c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_EXEC=" + prefix, "TODD_CACHE=" + cache})
		b, err := json.Marshal(check.Check(runwire.Broker, runwire.Kept, gitAdapter, storedToy{}, c, root, "calc.toy", toyCalcGreen))
		if err != nil {
			t.Fatal(err)
		}
		logged, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(b), string(logged)
	}

	cache := t.TempDir()
	judge(first, t.TempDir()) // for its map: with one, a check runs tests by name
	if _, runs := judge(first, cache); !strings.Contains(runs, "tests: test_") || !strings.Contains(runs, "mutants: test_") {
		t.Fatalf("the first check ran %q, want named tests and mutants, or the test shows nothing", runs)
	}
	want, _ := judge(fresh, t.TempDir())
	if !strings.Contains(want, `"allow"`) {
		t.Fatalf("verdict with an empty store %s, want allow", want)
	}
	for name, root := range map[string]string{"clone": clone, "worktree": worktree} {
		got, runs := judge(root, cache)
		if runs != "" {
			t.Errorf("%s ran %q, want no run: the first check stored each answer", name, runs)
		}
		if got != want {
			t.Errorf("%s: verdict %s, want the one with an empty store %s", name, got, want)
		}
	}
}
