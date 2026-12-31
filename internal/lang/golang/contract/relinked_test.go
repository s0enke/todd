package contract

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// An import can change what the tests of another package run: core imports
// side, whose init sets reg.On, and app then calls p and no longer q. app
// links other packages than the kept map knows, so the map refresh reruns
// its tests whole (#2215, #2229). With the old coverage of app, no test ran
// p, and the last edit, which breaks TestA, was allowed as a refactor. It is
// a contract test because toy cannot say that a package links others.
func TestMapRefreshRerunsAPackageThatLinksOthers(t *testing.T) {
	t.Parallel()
	const (
		core  = "package core\n\n// F adds one.\nfunc F(n int) int { return n + 1 }\n"
		linka = "package core\n\nimport _ \"example.com/m/side\"\n\n// F adds one.\nfunc F(n int) int { return n + 1 }\n"
		q     = "package app\n\nfunc q(n int) int {\n\treturn n + 1\n}\n"
		p     = "package app\n\nfunc p(n int) int {\n\tn++\n\treturn n\n}\n"
	)
	dir := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/m\n\ngo 1.24\n",
		"reg/reg.go":        "package reg\n\n// On is set by side.\nvar On bool\n",
		"side/side.go":      "package side\n\nimport \"example.com/m/reg\"\n\nfunc init() { reg.On = true }\n",
		"core/core.go":      core,
		"core/core_test.go": "package core\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F(1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
		"app/app.go":        "package app\n\nimport (\n\t\"example.com/m/core\"\n\t\"example.com/m/reg\"\n)\n\n// H asks core.\nfunc H(n int) int { return core.F(n) }\n\n// A adds one, by p or by q.\nfunc A(n int) int {\n\tif reg.On {\n\t\treturn p(n)\n\t}\n\treturn q(n)\n}\n",
		"app/p.go":          p,
		"app/q.go":          q,
		"app/app_test.go":   "package app\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A(1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n\nfunc TestH(t *testing.T) {\n\tif H(1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	for i, step := range []struct{ does, file, content, verdict, cause, names string }{
		{"import side and add a function that no test runs", "core/core.go", linka + "\n// Extra has no test.\nfunc Extra() int { return 7 }\n", "deny", "untested-change", ""},
		{"swap the operands in q", "app/q.go", strings.Replace(q, "n + 1", "1 + n", 1), "allow", "refactor", ""},
		{"import side", "core/core.go", linka, "allow", "refactor", ""},
		{"delete the increment in p", "app/p.go", strings.Replace(p, "\tn++\n", "", 1), "allow", "removal", "TestA"},
	} {
		got := check.Check(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, dir, step.file, step.content)

		if got.Verdict != step.verdict || got.Cause != step.cause || !strings.Contains(got.Reason, step.names) {
			t.Errorf("step %d (%s): got %s %q (reason %q), want %s %q that names %q",
				i+1, step.does, got.Verdict, got.Cause, got.Reason, step.verdict, step.cause, step.names)
		}
		if step.verdict == "allow" {
			write(t, filepath.Join(dir, step.file), step.content)
		}
	}
}
