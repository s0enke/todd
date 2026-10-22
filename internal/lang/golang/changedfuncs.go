package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"slices"
)

// ChangedFuncs names the functions and methods of src (incl. their doc
// comments) that hold a changed line, for mutation with --match. nil means
// the whole package: a new file (changed nil) or a changed line outside any
// function.
func (Go) ChangedFuncs(src []byte, changed map[int]bool) ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil || changed == nil {
		return nil, err
	}
	names := map[string]bool{}
	for line := range changed {
		name := ""
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			start := fn.Pos()
			if fn.Doc != nil {
				start = fn.Doc.Pos()
			}
			if fset.Position(start).Line <= line && line <= fset.Position(fn.End()).Line {
				name = fn.Name.Name
			}
		}
		if name == "" {
			return nil, nil
		}
		names[name] = true
	}
	return slices.Sorted(maps.Keys(names)), nil
}
