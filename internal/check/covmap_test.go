package check

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The map of HEAD is the map of the clean tree (#194), even when the latest
// map, of a dirty tree, needs no unit to run again for it: no test runs Mul.
func TestHeadMapIsOfTheCleanTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(mul string) string {
		return "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Mul(a, b int) int { return " + mul + " }\n"
	}
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc("a * b"),
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	l, c := golang.Go{}, LoadConfig()
	if _, problem := testUnits(l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}
	if _, problem := testUnits(l, c, root, map[string]string{"calc.go": calc("b * a")}); problem != "" {
		t.Fatal(problem)
	}

	if _, _, problem := beforeResult(l, c, root); problem != "" {
		t.Fatal(problem)
	}

	head, ok := covcache.LoadHead(root)
	sum := sha256.Sum256([]byte(calc("a * b")))
	if !ok || head.Tree.Files["calc.go"] != hex.EncodeToString(sum[:]) {
		t.Errorf("map of HEAD has calc.go %q (found %v), want the clean tree's", head.Tree.Files["calc.go"], ok)
	}
}

// The cached map stays on the lines of the code it maps (#211): after Add
// grew, a unit kept from the first map still points into Sub, so a change
// to Sub re-runs TestSub.
func TestCoverageMapFollowsMovedLines(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(add, sub string) string {
		return "package calc\n\nfunc Add(a, b int) int {\n" + add + "}\n\nfunc Sub(a, b int) int {\n" + sub + "}\n"
	}
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc("\treturn a + b\n", "\treturn a - b\n"),
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n",
	})
	grown := "\ts := a\n\ts += b\n\treturn s\n" // Add: lines 3-7, Sub: 9-11
	l, c := golang.Go{}, LoadConfig()

	var m lang.CoverageMap
	for _, files := range []map[string]string{
		nil,
		{"calc.go": calc(grown, "\treturn a - b\n")},
		{"calc.go": calc(grown, "\treturn a - b - 0\n")},
	} {
		var problem string
		if m, problem = testUnits(l, c, root, files); problem != "" {
			t.Fatal(problem)
		}
	}

	sub := false
	for _, u := range m.Units {
		for _, b := range u.Ran {
			if u.Test == "TestSub" {
				sub = true
				if b.From < 9 || b.To > 11 {
					t.Errorf("TestSub ran calc.go %d-%d, want lines of Sub (9-11)", b.From, b.To)
				}
			}
		}
	}
	if !sub {
		t.Errorf("no TestSub in the map: %v", m.Units)
	}
}
