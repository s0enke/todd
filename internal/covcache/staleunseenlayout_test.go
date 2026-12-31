package covcache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// An unseen file's function whose Body is equal and whose Layout differs
// re-runs the units standing for its lines, as for a changed body (#1648).
func TestStaleUnseenLayout(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "helper.go"), []byte(strings.Repeat("x\n", 10)), 0o644); err != nil {
		t.Fatal(err)
	}
	// helper.go's line 8 stands for calc.go's line 8 (TestB)
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "helper.go", Line: 8}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}, nil
	}
	shape := func(layout string) lang.Shape {
		return lang.Shape{Skeleton: "s1", Imports: "i1", Funcs: map[string]lang.Func{"B": {Body: "b1", Layout: layout, From: 7, To: 9}}}
	}
	cached := covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"helper.go": "h1"}, Shapes: map[string]lang.Shape{"helper.go": shape("bl1")}},
		Map:  lang.CoverageMap{Unseen: []string{"helper.go"}, Packages: map[string]string{"calc": "."}, Units: []lang.Unit{{Package: "calc", Test: "TestB", Ran: []lang.Block{{File: "calc.go", From: 7, To: 9}}}}},
	}
	now := covermap.Tree{Files: map[string]string{"helper.go": "h2"}, Shapes: map[string]lang.Shape{"helper.go": shape("bl2")}}

	stale, by, all := staleness.StaleWith(cached, now, root, standing, nil)

	if all || len(stale) != 1 || stale[0].Test != "TestB" || by["by_unseen"] != 1 {
		t.Errorf("stale %v, by %v, all %v; want TestB by_unseen", stale, by, all)
	}
}
