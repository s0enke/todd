package added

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

// An edit that only adds a test looks for mutants no test detected before
// with only the tests that ran their code (#497): TestAdd and the added
// TestAddAgain, not TestSub.
func TestOfMutatesWithTheTestsThatRanTheCode(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"calc_test.go": old,
	})
	var runs [][]string
	l := selected{mu: &sync.Mutex{}, tests: &runs}

	_, problem := Of(l, runner.LoadConfig(), root, "calc_test.go", old+"\nfunc TestAddAgain(t *testing.T) {\n\tif Add(1, 1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n")

	if problem != "" || len(runs) == 0 {
		t.Fatalf("runs %v, problem %q; want mutation runs of only some tests", runs, problem)
	}
	for _, tests := range runs {
		if !slices.Equal(tests, []string{"TestAdd", "TestAddAgain"}) {
			t.Errorf("a mutation run of %v, want only TestAdd and TestAddAgain", tests)
		}
	}
}
