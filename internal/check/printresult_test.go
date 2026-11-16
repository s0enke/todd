package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Result names why a project has no result, and prints nothing then: no
// project root (#278), a time setting that is no duration (#523), tests
// the exec prefix cannot run.
func TestResultProblems(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"" + pinsAdd,
	})
	for _, c := range []struct {
		name string
		l    lang.Language
		env  []string
		want string
	}{
		{"no project root", nil, nil, "no project root at or above " + root},
		{"bad time setting", golang.Go{}, []string{"TODD_TEST_TIMEOUT=soon"}, "TODD_TEST_TIMEOUT"},
		{"exec prefix fails", golang.Go{}, []string{"TODD_EXEC=false"}, "TODD_EXEC"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
			if err != nil {
				t.Fatal(err)
			}
			stdout := os.Stdout
			os.Stdout = out
			defer func() { os.Stdout = stdout }()

			problem := Result(c.l, runner.ConfigFrom(c.env), root)

			b, _ := os.ReadFile(out.Name())
			if !strings.Contains(problem, c.want) || len(b) != 0 {
				t.Errorf("problem %q, stdout %q; want a problem naming %q, nothing printed", problem, b, c.want)
			}
		})
	}
}
