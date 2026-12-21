package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// zeroTests is an adapter whose every test run finds no test; each run
// logs a line to log.
type zeroTests struct {
	lang.Language
	log string
}

func (zeroTests) Classify(path string) lang.Kind {
	switch {
	case strings.HasSuffix(path, "_test.go"):
		return lang.Test
	case strings.HasSuffix(path, ".go"):
		return lang.Production
	}
	return lang.Other
}

func (zeroTests) Manifest() string { return "go.mod" }

func (z zeroTests) run() []string { return []string{"sh", "-c", "echo >> " + z.log} }

func (z zeroTests) TestCommand(time.Duration) []string { return z.run() }

func (z zeroTests) NamedTestsCommand(time.Duration, []string) []string { return z.run() }

func (z zeroTests) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return z.run()
}

func (zeroTests) UnitResults([]byte) map[lang.UnitID]bool { return nil }

func (zeroTests) Shape(src []byte) (lang.Shape, error) { return lang.Shape{Skeleton: string(src)}, nil }

func (zeroTests) Parse([]byte) (lang.Result, string) { return lang.Amber, "zero-tests" }

// A production edit on a tree whose tests find none is denied at once
// (Q60): nothing runs after the runs of the tree before it. The tree is
// dirty, so there is no map of HEAD to build.
func TestCheckEditNoRedBeforeRunsNothingMore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n", "calc.go": "package calc\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc.go"), add) // dirty: no map of HEAD
	l := zeroTests{log: filepath.Join(t.TempDir(), "runs")}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
	runs := func() int {
		b, _ := os.ReadFile(l.log)
		_ = os.Remove(l.log)
		return strings.Count(string(b), "\n")
	}
	state, _ := result.BeforeOf(result.Kept, git.Adapter{}, l, c, root, nil)
	before := runs()

	got := checkEdit(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, l, c, root, "calc.go", add+"\nfunc Sub(a, b int) int { return a - b }\n")

	if got.Verdict != "deny" || got.Cause != "amber/zero-tests" || state.Cause != "zero-tests" || runs() != before {
		t.Errorf("got %+v after its runs, want deny amber/zero-tests after the %d runs of the tree before", got, before)
	}
}
