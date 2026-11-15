package runner

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A package re-run whole replaces all its units in the map: a data set
// gone with a change outside the tests (the cases in another file) leaves
// no unit behind, though its test is the same.
func TestCoverageMapWholePackageDropsGoneDataSets(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	cases := func(names ...string) string {
		return "package calc\n\nvar cases = []string{\"" + strings.Join(names, "\", \"") + "\"}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":        "module example.com/calc\n\ngo 1.24\n",
		"calc.go":       "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go":  "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tfor _, c := range cases {\n\t\tt.Run(c, func(t *testing.T) { _ = Add(2, 3) })\n\t}\n}\n",
		"cases_test.go": cases("a", "b"),
	})
	c := LoadConfig()
	c.TestTimeout = time.Minute
	if _, _, problem := CoverageMap(golang.Go{}, c, root, nil); problem != "" {
		t.Fatal(problem)
	}

	m, _, problem := CoverageMap(golang.Go{}, c, root, map[string]string{"cases_test.go": cases("a")})

	var tests []string
	for _, u := range m.Units {
		tests = append(tests, u.Test)
	}
	if slices.Sort(tests); problem != "" || slices.Contains(tests, "TestAdd/b") || !slices.Contains(tests, "TestAdd/a") {
		t.Errorf("units %v, problem %q; want TestAdd/a and no TestAdd/b", tests, problem)
	}
}

// A coverage map without a shadow copy says so.
func TestCoverageMapWithoutShadowCopy(t *testing.T) {
	t.Parallel()

	_, _, problem := CoverageMap(commanded{argv: []string{"true"}}, ConfigFrom(nil), filepath.Join(t.TempDir(), "missing"), nil)

	if !strings.Contains(problem, "could not copy the project") {
		t.Errorf("problem %q, want the copy's", problem)
	}
}
