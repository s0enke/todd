package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A cached map built with another env or exec prefix is rebuilt whole
// (#1786), as is one from before maps held them; that rebuild refreshes it.
// With the same ones it stands.
func TestCoverageRunEnvironment(t *testing.T) {
	for _, tc := range []struct {
		name        string
		env         []string
		prefix      string
		beforeMaps1 bool // the saved map holds no environment
		runs        bool
	}{
		{"the same", []string{"A=1"}, "env B=1", false, false},
		{"another env", []string{"A=2"}, "env B=1", false, true},
		{"another exec prefix", []string{"A=1"}, "env B=2", false, true},
		{"a map from before", []string{"A=1"}, "env B=1", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_add_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n",
			})
			c := LoadConfig()
			c.Env, c.ExecPrefix = []string{"A=1"}, "env B=1"
			if _, _, problem := CoverageMap(git.Adapter{}, toy.Toy{}, c, root, nil); problem != "" {
				t.Fatal(problem)
			}
			if tc.beforeMaps1 {
				saved, _ := covcache.Load(root)
				saved.Tree.Toolchain = ""
				if err := covcache.Save(root, saved); err != nil {
					t.Fatal(err)
				}
			}
			c.Env, c.ExecPrefix = tc.env, tc.prefix

			_, ran, _, problem := CoverageRun(git.Adapter{}, toy.Toy{}, c, root, nil, nil, false)
			_, again, _, problemAgain := CoverageRun(git.Adapter{}, toy.Toy{}, c, root, nil, nil, false)

			want := 0
			if tc.runs {
				want = 2 // every unit
			}
			if len(ran) != want || problem != "" {
				t.Errorf("ran %v, problem %q; want %d units run", ran, problem, want)
			}
			if len(again) != 0 || problemAgain != "" {
				t.Errorf("a repeat ran %v, problem %q; want none", again, problemAgain)
			}
		})
	}
}
