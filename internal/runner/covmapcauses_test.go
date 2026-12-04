package runner

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A map run of only the stale units says on its coverage map line what
// made them stale (#1015): a changed body counts under by_func. A full
// build counts none.
func TestCoverageMapLineCountsCauses(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"zero.toy":      "zero() {\n\techo 0\n}\n",
		"zero_test.toy": ". ./zero.toy\ntest_zero() {\n\t[ \"$(zero)\" = 0 ]\n}\n",
	})
	l, c := toy.Toy{}, LoadConfig()
	for _, step := range []struct {
		name  string
		files map[string]string
		want  map[string]any
	}{
		{"full build", nil, map[string]any{}},
		{"a body changed", map[string]string{"calc.toy": "add() {\n\techo $(($2 + $1))\n}\n"}, map[string]any{"by_func": float64(1)}},
	} {
		c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

		if _, _, problem := CoverageMap(l, c, root, step.files); problem != "" {
			t.Fatal(problem)
		}

		var line map[string]any
		for _, r := range records(t, c.Metrics) {
			if r["msg"] == "coverage map" {
				line = r
			}
		}
		got := map[string]any{}
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_unseen", "whole_pkgs"} {
			if v, ok := line[k]; ok {
				got[k] = v
			}
		}
		if len(got) != len(step.want) || got["by_func"] != step.want["by_func"] {
			t.Errorf("%s: causes %v; want %v", step.name, got, step.want)
		}
	}
}
