//go:build php

package php

import (
	"cmp"
	"maps"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Codeception 5 runs only the units or the named test methods asked for: a
// method by its class, a whole class, a name in any class. A name is not a
// prefix of another (testAdds, testAddsMore). Real Codeception, in the php
// compose service (make corpus-php).
func TestRunsOnly(t *testing.T) {
	calc, other := `Tests\Unit\CalcTest`, `Tests\Unit\OtherTest`
	for _, c := range []struct {
		name string
		argv []string
		want [][2]string
	}{
		{"unit", PHP{}.UnitsCommand("1m", []lang.Unit{{Package: calc, Test: "testAdds"}}),
			[][2]string{{calc, "testAdds"}}},
		{"unit and class", PHP{}.UnitsCommand("1m", []lang.Unit{{Package: calc, Test: "testAdds"}, {Package: other}}),
			[][2]string{{calc, "testAdds"}, {other, "testAdds"}, {other, "testZero"}}},
		{"units none", PHP{}.UnitsCommand("1m", []lang.Unit{}), nil},
		{"named", PHP{}.NamedTestsCommand("1m", []string{"testAdds"}),
			[][2]string{{calc, "testAdds"}, {other, "testAdds"}}},
		{"named none", PHP{}.NamedTestsCommand("1m", nil), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS("testdata/units")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(c.argv[0], c.argv[1:]...)
			cmd.Dir = dir
			stdout, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			got := slices.SortedFunc(maps.Keys((PHP{}).UnitResults(stdout)), func(a, b [2]string) int {
				return cmp.Compare(a[0]+":"+a[1], b[0]+":"+b[1])
			})
			if !slices.Equal(got, c.want) {
				t.Errorf("ran %v, want %v", got, c.want)
			}
		})
	}
}
