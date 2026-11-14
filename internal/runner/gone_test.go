package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// mapRun is Go whose coverage map run prints a canned map instead of
// running a toolchain: TestAdd's and TestSub's units when asked for every
// unit, else TestAdd's alone. It records what each run was asked for.
type mapRun struct {
	golang.Go
	asked *[]string
}

func (k mapRun) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	units := `{"Package":"example.com/calc","Test":"TestAdd","Ran":[{"File":"calc.go","From":3,"To":3}]}`
	if only == nil {
		*k.asked = append(*k.asked, "all")
		units += `,{"Package":"example.com/calc","Test":"TestSub","Ran":[{"File":"calc.go","From":5,"To":5}]}`
	}
	for _, u := range only {
		*k.asked = append(*k.asked, u.Test)
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", `{"Units":[` + units + `],"Packages":{"example.com/calc":"."}}`}}
}

// A test deleted from a file whose other code is unchanged leaves the map
// without a re-run of its package (Q90): with nothing else stale no unit
// runs, with Add changed only TestAdd does.
func TestCoverageMapForgetsGoneTest(t *testing.T) {
	calc := func(add string) string {
		return "package calc\n\nfunc Add(a, b int) int { return " + add + " }\n\nfunc Sub(a, b int) int { return a - b }\n"
	}
	tests := func(names ...string) string {
		src := "package calc\n\nimport \"testing\"\n"
		for _, name := range names {
			src += "\nfunc " + name + "(t *testing.T) {}\n"
		}
		return src
	}
	for _, tc := range []struct {
		name, add string
		asked     []string
	}{
		{"nothing else stale", "a + b", []string{"all"}},
		{"Add changed", "b + a", []string{"all", "TestAdd"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"go.mod":       "module example.com/calc\n\ngo 1.24\n",
				"calc.go":      calc("a + b"),
				"calc_test.go": tests("TestAdd", "TestSub"),
			})
			var asked []string
			l, c := mapRun{asked: &asked}, LoadConfig()
			if _, _, problem := CoverageMap(l, c, root, nil); problem != "" {
				t.Fatal(problem)
			}

			m, _, problem := CoverageMap(l, c, root, map[string]string{"calc.go": calc(tc.add), "calc_test.go": tests("TestAdd")})

			saved, _ := covcache.Load(root)
			for _, got := range []lang.CoverageMap{m, saved.Map} {
				if problem != "" || len(got.Units) != 1 || got.Units[0].Test != "TestAdd" || !slices.Equal(asked, tc.asked) {
					t.Errorf("map %v, problem %q, asked %v; want TestAdd alone, asked %v", got.Units, problem, asked, tc.asked)
				}
			}
		})
	}
}
