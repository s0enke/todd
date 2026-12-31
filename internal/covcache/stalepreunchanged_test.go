package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A map from before Layout is rebuilt whole even where no file changed:
// a comment edit inside a function was code-unchanged, so the old todd may
// have saved the file's new hash with its blocks off (#1648).
func TestStalePreLayoutMapOfAnUnchangedFile(t *testing.T) {
	shape := func(layout string) lang.Shape {
		return lang.Shape{Skeleton: "s1", Funcs: map[string]lang.Func{"F": {Body: "f1", Layout: layout, From: 3, To: 5}}}
	}
	old := covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"f.go": "h1"}, Shapes: map[string]lang.Shape{"f.go": shape("")}},
		Map:  lang.CoverageMap{Packages: map[string]string{"p": "."}, Units: []lang.Unit{{Package: "p", Test: "TestF", Ran: []lang.Block{{File: "f.go", From: 4, To: 4}}}}},
	}
	now := covermap.Tree{Files: map[string]string{"f.go": "h1"}, Shapes: map[string]lang.Shape{"f.go": shape("fl1")}}

	if _, all := staleness.StaleThrough(old, now, "", nil); !all {
		t.Error("all = false, want a rebuild of a map without Layout")
	}
}
