package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// lockedGo is Go with a vendor folder mounted for go.sum.
type lockedGo struct{ golang.Go }

func (lockedGo) Vendor() (dir, lock string) { return "vendor", "go.sum" }

const (
	treeTest = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	treeMod  = "module example.com/calc\n\ngo 1.24\n"
)

func treeAdd(body string) string {
	return "package calc\n\nfunc Add(a, b int) int {\n\treturn " + body + "\n}\n"
}

// A checkpoint's way through its rules (#276): an unknown base and a red
// tree are denied, a changed lock file skips it, and the change since the
// base is a refactor from green when no test changed (though the base was
// red) or the changed tests pass on the base's code (Q75).
func TestCheckTreePaths(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for _, c := range []struct {
		name           string
		head, now      map[string]string // committed; the working tree's changes
		base           string
		verdict, cause string
	}{
		{name: "unknown base", head: map[string]string{"calc.go": treeAdd("a + b"), "calc_test.go": treeTest}, base: "nosuch", verdict: "deny", cause: "todd-error"},
		{name: "lock changed", head: map[string]string{"calc.go": treeAdd("a + b"), "calc_test.go": treeTest, "go.sum": "a\n"}, now: map[string]string{"go.sum": "b\n"}, verdict: "allow", cause: "skipped"},
		{name: "red tree", head: map[string]string{"calc.go": treeAdd("a + b"), "calc_test.go": treeTest}, now: map[string]string{"calc.go": treeAdd("a - b")}, verdict: "deny", cause: "red"},
		{name: "fix, no test changed", head: map[string]string{"calc.go": treeAdd("a - b"), "calc_test.go": treeTest}, now: map[string]string{"calc.go": treeAdd("a + b")}, verdict: "allow", cause: "refactor"},
		{name: "refactor, a test added that passes on the base", head: map[string]string{"calc.go": treeAdd("a + b"), "calc_test.go": treeTest},
			now: map[string]string{"calc.go": treeAdd("b + a"), "calc_test.go": treeTest + "\nfunc TestAddZero(t *testing.T) {\n\tif Add(0, 0) != 0 {\n\t\tt.Fatal(\"want 0\")\n\t}\n}\n"}, verdict: "allow", cause: "refactor"},
	} {
		files := map[string]string{"go.mod": treeMod}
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

		got := CheckTree(lockedGo{}, runner.LoadConfig(), root, base)

		if got.Verdict != c.verdict || got.Cause != c.cause {
			t.Errorf("%s: got %+v, want %s %s", c.name, got, c.verdict, c.cause)
		}
	}
}

// A checkpoint's runs know the project root (TODD_ROOT): here the exec
// prefix fails without it.
func TestCheckTreeSetsRoot(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": treeMod, "calc.go": treeAdd("a + b"), "calc_test.go": treeTest})
	fixture.WriteFile(t, filepath.Join(root, "calc.go"), treeAdd("b + a"))
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\n[ -n \"$TODD_ROOT\" ] || exit 9\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}

	got := CheckTree(golang.Go{}, runner.ConfigFrom([]string{"TODD_EXEC=" + prefix, "TODD_TEST_TIMEOUT=60s"}), root, "HEAD")

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow: the runs had TODD_ROOT", got)
	}
}

// An edit whose check ends past TODD_DEADLINE is a todd error, whatever
// its verdict.
func TestCheckPastDeadline(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": treeMod, "calc.go": treeAdd("a + b")})

	got := Check(golang.Go{}, runner.ConfigFrom([]string{"TODD_DEADLINE=1ns"}), root, "README.md", "# calc\n")

	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got %+v, want deny todd-error", got)
	}
}
