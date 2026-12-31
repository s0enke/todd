package covcache

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// shapes is an adapter whose .x files are production code, shaped by their
// text, that can't split them into declarations.
type shapes struct{ lang.Language }

func (shapes) Classify(path string) lang.Kind {
	if filepath.Ext(path) == ".x" {
		return lang.Production
	}
	return lang.Other
}

func (shapes) Shape(src []byte) (lang.Shape, error) { return lang.Shape{Skeleton: string(src)}, nil }

// splits is shapes that splits a file into one declaration, its text.
type splits struct{ shapes }

func (splits) Decls(src []byte) ([]lang.Decl, error) {
	return []lang.Decl{{Source: string(src)}}, nil
}

// Scan keeps a production file's declarations, if the adapter splits them
// (#720): a new file's tell whether old code may change.
func TestScanProductionDecls(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc.x"), []byte("calc"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		l    staleness.Shaper
		want []lang.Decl
	}{
		{"split", splits{}, []lang.Decl{{Source: "calc"}}},
		{"can't split", shapes{}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := staleness.Scan(git.Adapter{}, root, c.l)

			if decls := got.Decls["calc.x"]; err != nil || !slices.Equal(decls, c.want) {
				t.Errorf("declarations %+v (err %v), want %+v", decls, err, c.want)
			}
		})
	}
}
