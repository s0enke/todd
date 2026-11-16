package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// lockedToy is toy with a vendor folder mounted for toy.lock.
type lockedToy struct{ toy.Toy }

func (lockedToy) Vendor() (dir, lock string) { return "vendor", "toy.lock" }

const (
	treeTest = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	treeMod  = "module example.com/calc\n\ngo 1.24\n"
	// toyTreeTest is treeTest in toy.
	toyTreeTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
)

func treeAdd(body string) string {
	return "package calc\n\nfunc Add(a, b int) int {\n\treturn " + body + "\n}\n"
}

// toyTreeAdd is treeAdd in toy.
func toyTreeAdd(body string) string {
	return "add() {\n\techo $((" + body + "))\n}\n"
}

// A checkpoint's way through its rules (#276): an unknown base and a red
// tree are denied, a changed lock file skips it, and a fix with no test
// changed is a refactor (though the base was red). Whether the change since
// the base is from green is TestBaseState's (Q75).
func TestCheckTreePaths(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for _, c := range []struct {
		name           string
		head, now      map[string]string // committed; the working tree's changes
		base           string
		verdict, cause string
	}{
		{name: "unknown base", head: map[string]string{"calc.toy": toyTreeAdd("$1 + $2"), "calc_test.toy": toyTreeTest}, base: "nosuch", verdict: "deny", cause: "todd-error"},
		{name: "lock changed", head: map[string]string{"calc.toy": toyTreeAdd("$1 + $2"), "calc_test.toy": toyTreeTest, "toy.lock": "a\n"}, now: map[string]string{"toy.lock": "b\n"}, verdict: "allow", cause: "skipped"},
		{name: "red tree", head: map[string]string{"calc.toy": toyTreeAdd("$1 + $2"), "calc_test.toy": toyTreeTest}, now: map[string]string{"calc.toy": toyTreeAdd("$1 - $2")}, verdict: "deny", cause: "red"},
		{name: "fix, no test changed", head: map[string]string{"calc.toy": toyTreeAdd("$1 - $2"), "calc_test.toy": toyTreeTest}, now: map[string]string{"calc.toy": toyTreeAdd("$1 + $2")}, verdict: "allow", cause: "refactor"},
	} {
		files := map[string]string{}
		for f, s := range c.head {
			files[f] = s
		}
		root := fixture.Committed(t, files)
		for f, s := range c.now {
			fixture.WriteFile(t, filepath.Join(root, f), s)
		}
		base := c.base
		if base == "" {
			base = "HEAD"
		}

		got := CheckTree(lockedToy{}, runner.LoadConfig(), root, base)

		if got.Verdict != c.verdict || got.Cause != c.cause {
			t.Errorf("%s: got %+v, want %s %s", c.name, got, c.verdict, c.cause)
		}
	}
}

// An edit whose check ends past TODD_DEADLINE is a todd error, whatever
// its verdict.
func TestCheckPastDeadline(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2")})

	got := Check(toy.Toy{}, runner.ConfigFrom([]string{"TODD_DEADLINE=1ns"}), root, "README.md", "# calc\n")

	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got %+v, want deny todd-error", got)
	}
}
