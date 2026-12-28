package contract

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// A file only a package's tests embed is no built file either (#1913), be it
// a test of the package or of its _test package; the other files of the
// embedded programs are.
func TestListReachBuiltLeavesOutWhatTestsEmbed(t *testing.T) {
	t.Parallel()
	const calc = "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
	dir := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      calc,
		"calc/calc_test.go": "package calc\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed neg/main.go\nvar neg string\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 || neg == \"\" {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"calc/x_test.go":    "package calc_test\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed sub/main.go\nvar sub string\n\nfunc TestSub(t *testing.T) {\n\tif sub == \"\" {\n\t\tt.Fatal(\"want a program\")\n\t}\n}\n",
		"calc/neg/main.go":  "package main\n\nfunc main() { neg() }\n",
		"calc/neg/neg.go":   "package main\n\nfunc neg() {}\n",
		"calc/sub/main.go":  "package main\n\nfunc main() { sub() }\n",
		"calc/sub/sub.go":   "package main\n\nfunc sub() {}\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	_, built := mutation.ListReachBuiltBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", calc, []string{"calc"})

	if want := map[string]bool{"calc/calc.go": true, "calc/neg/neg.go": true, "calc/sub/sub.go": true}; !maps.Equal(built, want) {
		t.Errorf("built %v, want %v", built, want)
	}
}
