package refactor

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// selected is Go that keeps the tests of each mutation run of only some
// tests.
type selected struct {
	golang.Go
	mu    *sync.Mutex
	tests *[][]string
}

func (s selected) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.tests = append(*s.tests, tests)
	return s.Go.TestsMutation(dir, funcs, tests, limit)
}

// A test edit's mutants run only the tests that ran their code (#497), on
// the tree after the edit and, for the mutants that escape, before it:
// TestAdd and TestAddAgain for Add, never TestSub. In a package without
// production code, the mutated package's tests that ran it: calc's TestAdd,
// not the edited e2e test. A weakened TestAdd lets Add's mutants escape, so
// they run again before the edit.
func TestOfMutatesWithTheTestsThatRanTheCode(t *testing.T) {
	calcTest := func(add string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n" + add + "\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	}
	checked, weak := calcTest("\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}"), calcTest("\t_ = Add(2, 3)")
	e2e := func(name string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	again := "package calc\n\nimport \"testing\"\n\nfunc TestAddAgain(t *testing.T) {\n\tif Add(1, 1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
	for _, c := range []struct {
		name, file, content string
		files               map[string]string
		want                []string
		runs                int // mutation runs of only some tests; 0: any
	}{
		{"after the edit", "calc_test.go", calcTest("\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want five\")\n\t}"), map[string]string{"add_test.go": again}, []string{"TestAdd", "TestAddAgain"}, 0},
		{"before the edit too", "calc_test.go", weak, nil, []string{"TestAdd"}, 2},
		{"a package without production code", "e2e/add_test.go", e2e("TestAddFromOutside"), map[string]string{"e2e/add_test.go": e2e("TestAdd")}, []string{"TestAdd"}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{
				"go.mod":       "module example.com/calc\n\ngo 1.24\n",
				"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
				"calc_test.go": checked,
			}
			for f, src := range c.files {
				files[f] = src
			}
			root := fixture.Committed(t, files)
			var runs [][]string
			l := selected{mu: &sync.Mutex{}, tests: &runs}

			v := Of(l, runner.LoadConfig(), root, c.file, c.content)

			if v.Cause == "todd-error" || len(runs) == 0 || c.runs != 0 && len(runs) != c.runs {
				t.Fatalf("verdict %v, runs %v; want mutation runs of only some tests", v, runs)
			}
			for _, tests := range runs {
				if !slices.Equal(tests, c.want) {
					t.Errorf("a mutation run of %v, want only %v (all runs: %v)", tests, c.want, runs)
				}
			}
		})
	}
}
