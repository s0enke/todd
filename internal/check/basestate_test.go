package check

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// buggyBase is Go whose test runs need no toolchain: each fails if calc.go
// holds a - b, the base's bug, and passes otherwise.
type buggyBase struct{ golang.Go }

const buggyRun = `a=pass; grep -qF 'a - b' calc.go && a=fail; printf '{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}\n{"Action":"%s","Package":"example.com/calc","Test":"TestAdd"}\n' "$a"`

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
	zero := treeTest + "\nfunc TestAddZero(t *testing.T) {\n\tif Add(0, 0) != 0 {\n\t\tt.Fatal(\"want 0\")\n\t}\n}\n"
	for _, c := range []struct {
		name      string
		base, now string // calc.go's body
		test      string // calc_test.go now
		want      lang.Result
	}{
		{"no test changed", "a - b", "a + b", treeTest, lang.Green},
		{"a changed test passes on the base", "a + b", "b + a", zero, lang.Green},
		{"a changed test fails on the base", "a - b", "a + b", zero, lang.Red},
	} {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		root := fixture.Committed(t, map[string]string{"go.mod": treeMod, "calc.go": treeAdd(c.base), "calc_test.go": treeTest})
		fixture.WriteFile(t, filepath.Join(root, "calc.go"), treeAdd(c.now))
		fixture.WriteFile(t, filepath.Join(root, "calc_test.go"), c.test)
		cfg := runner.LoadConfig()
		cfg.Base, cfg.TestTimeout = "HEAD", 10*time.Second

		if got := baseState(buggyBase{}, cfg, root); got.Result != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got.Result, c.want)
		}
	}
}
