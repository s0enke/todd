export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/base/mapasksport_test.go <<'GO'
package base

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runport/fake"
)

// Map asks the port it is handed and nothing else: with the in-memory
// store the root is no directory and no file is read. The last green's
// map comes before HEAD's; one from before Layout is none (#1648).
func TestMapAsksThePortItIsHanded(t *testing.T) {
	of := func(test, layout string) covermap.Cache {
		return covermap.Cache{
			Tree: covermap.Tree{Shapes: map[string]lang.Shape{"calc.go": {Funcs: map[string]lang.Func{"Add": {Layout: layout}}}}},
			Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: test}}},
		}
	}
	const root = "/no/such/project"
	for name, tc := range map[string]struct {
		last, head *covermap.Cache
		want       string
	}{
		"nothing kept":                         {},
		"HEAD's only":                          {head: ptr(of("TestHead", "a1")), want: "TestHead"},
		"both: the last green's":               {last: ptr(of("TestLast", "a1")), head: ptr(of("TestHead", "a1")), want: "TestLast"},
		"the last green's before Layout":       {last: ptr(of("TestLast", "")), head: ptr(of("TestHead", "a1")), want: "TestHead"},
		"both before Layout":                   {last: ptr(of("TestLast", "")), head: ptr(of("TestHead", ""))},
		"kept for another root: none for ours": {},
	} {
		t.Run(name, func(t *testing.T) {
			kept := &fake.KeptMaps{}
			_ = kept.SaveHead("/another", of("TestOther", "a1"))
			if tc.last != nil {
				_ = kept.SaveLastGreen(root, *tc.last)
			}
			if tc.head != nil {
				_ = kept.SaveHead(root, *tc.head)
			}
			m, ok := Map(kept, root)
			got := ""
			if ok {
				got = m.Map.Units[0].Test
			}
			if got != tc.want {
				t.Errorf("Map = %q (%v), want %q", got, ok, tc.want)
			}
		})
	}
}
GO
