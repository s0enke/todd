package mutation

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// byName is an adapter whose units run says by their names how it ends:
// TestGone units find no test, TestFails fails, TestBroken does not build,
// any other passes.
type byName struct{ lang.Language }

func (byName) Classify(path string) lang.Kind {
	if strings.HasSuffix(path, "_test.go") {
		return lang.Test
	}
	return lang.Production
}

func (byName) Manifest() string { return "go.mod" }

func (byName) TestCommand(time.Duration) []string { return []string{"echo", "pass"} }

func (byName) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	end := "pass"
	for _, u := range units {
		switch u.Test {
		case "TestFails":
			end = "fail"
		case "TestBroken":
			end = "broken"
		case "TestGone":
			if end == "pass" && len(units) == 1 {
				end = "none"
			}
		}
	}
	return []string{"echo", end}
}

func (byName) Parse(stdout []byte) (lang.Result, string) {
	switch strings.TrimSpace(string(stdout)) {
	case "none":
		return lang.Amber, "zero-tests"
	case "fail":
		return lang.Red, ""
	case "broken":
		return lang.Amber, "compile-error"
	}
	return lang.Green, ""
}

func (byName) UnitResults([]byte) map[lang.UnitID]bool { return nil }

// A pass-2 run in which no test ran does not catch the mutant (#707): its
// planned tests are gone from the edited tree, as after a cut. That holds
// for the killer hint run alone too. A failing test and a failed build
// still catch it.
func TestZeroTestsRunCatchesNothing(t *testing.T) {
	src := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n", "calc.go": src})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	unit := func(test string) lang.Unit { return lang.Unit{Package: "example.com/calc", Test: test} }
	gone, kept := []lang.Unit{unit("TestGone")}, []lang.Unit{unit("TestKept")}
	for _, c := range []struct {
		name     string
		plan     covcache.Plan
		survived bool
	}{
		{"planned tests gone", covcache.Plan{Rest: gone, Among: gone}, true},
		{"killer hint gone", covcache.Plan{Alone: gone, Rest: kept, Among: kept}, true},
		{"a test fails", covcache.Plan{Rest: []lang.Unit{unit("TestFails")}, Among: kept}, false},
		{"no build", covcache.Plan{Rest: []lang.Unit{unit("TestBroken")}, Among: kept}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			cfg := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})

			survived, _, problem := runMutant(toddignore.VCS, byName{}, cfg, root, map[string]string{"calc.go": src}, m, c.plan, c.plan)

			if survived != c.survived || problem != "" {
				t.Errorf("survived %v, problem %q; want %v", survived, problem, c.survived)
			}
		})
	}
}

// A Q71 mutant run in which no test ran does not catch the mutant either
// (#707): the tests chosen for it are gone. A failing test still does.
func TestZeroTestsMutantRunNotCaught(t *testing.T) {
	src := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n", "calc.go": src})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	for _, c := range []struct {
		test   string
		caught bool
	}{
		{"TestGone", false},
		{"TestFails", true},
	} {
		t.Run(c.test, func(t *testing.T) {
			cfg := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})

			got, problem := Caught(toddignore.VCS, byName{}, cfg, nil, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
				return []lang.Unit{{Package: "example.com/calc", Test: c.test}}
			})

			if len(got) != 1 || got[0] != c.caught || problem != "" {
				t.Errorf("caught %v, problem %q; want %v", got, problem, c.caught)
			}
		})
	}
}
