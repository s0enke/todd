package contract

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A new import lands with no check, as from a merge: a imports b, which the
// test of p linked already, so no set of linked packages changes. b now
// initializes before a, and a keeps the value that b set. The test of p runs
// no line that changed, and the start still says that it is red (#2233). It is
// a contract test because toy gives no order of initialization.
func TestTheStartIsRedAfterAnImportThatChangesTheOrder(t *testing.T) {
	t.Parallel()
	const (
		a    = "package a\n\nimport \"example.com/m/reg\"\n\n// Snap is the value that a finds.\nvar Snap = reg.Val\n"
		does = "package other\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif Two() != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
	)
	dir := fixture.Committed(t, map[string]string{
		"go.mod":         "module example.com/m\n\ngo 1.24\n",
		"reg/reg.go":     "package reg\n\n// Val is set by b.\nvar Val int\n",
		"a/a.go":         a,
		"b/b.go":         "package b\n\nimport \"example.com/m/reg\"\n\nfunc init() { reg.Val = 5 }\n",
		"p/p.go":         "package p\n\nimport (\n\t\"example.com/m/a\"\n\t_ \"example.com/m/b\"\n)\n\n// Snap is what a found.\nfunc Snap() int { return a.Snap }\n",
		"p/p_test.go":    "package p\n\nimport \"testing\"\n\nfunc TestSnap(t *testing.T) {\n\tif Snap() != 0 {\n\t\tt.Fatal(\"want 0\")\n\t}\n}\n",
		"other/other.go": "package other\n\n// Two has no test yet.\nfunc Two() int { return 1 }\n",
	})
	t.Cleanup(func() { cachedir.Drop(dir) }) // the record is in the user's cache: a parallel test cannot set HOME
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})

	before := check.Check(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, dir, "other/other_test.go", does)
	kept, _ := runwire.Kept.Latest(dir)
	if passed := slices.ContainsFunc(kept.Map.Units, func(u lang.Unit) bool { return u.Test == "TestSnap" && !u.Failed }); !passed || kept.Edges["example.com/m/p"] == "" {
		t.Fatalf("the first check kept the units %v and the hashes %v, want TestSnap as passed and a hash for p: without them the second check runs all tests", kept.Map.Units, kept.Edges)
	}
	fixture.WriteFile(t, filepath.Join(dir, "a/a.go"), "package a\n\nimport (\n\t_ \"example.com/m/b\"\n\t\"example.com/m/reg\"\n)\n\n// Snap is the value that a finds.\nvar Snap = reg.Val\n")
	after := check.Check(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, dir, "other/other_test.go", does)

	if before.Start != "green" || after.Start != "red" {
		t.Errorf("got the starts %q and %q, want green and red (reasons %q and %q)", before.Start, after.Start, before.Reason, after.Reason)
	}
}
