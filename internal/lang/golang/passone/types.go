package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// typed is a package type-checked from export data (#1105): info records the
// type of every expression, over the files parsed into fset, with pkg the
// checked package.
type typed struct {
	info  *types.Info
	fset  *token.FileSet
	files []*ast.File
	pkg   *types.Package
}

// typeInfo type-checks the package pkg under root from the export data of its
// dependencies (#1105): one `go list -deps -export` run gives each dependency's
// compiled export file, the gc importer reads them, and types.Check records the
// type of every expression. The source importer is 0.7-2s per package, so
// export data is used instead. go list lists the named package last; it has
// validated the JSON and the files, so a decode or parse there cannot fail.
// Check's errors are swallowed: an expression the checker cannot type has no
// entry, and exprType falls back for it.
func typeInfo(root, pkg string) (*typed, error) {
	cmd := exec.Command("go", "list", "-deps", "-export", "-json=ImportPath,Export,Dir,GoFiles", "./"+pkg)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	exports := map[string]string{}
	var target struct {
		ImportPath, Dir string
		GoFiles         []string
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p struct {
			ImportPath, Export, Dir string
			GoFiles                 []string
		}
		_ = dec.Decode(&p)
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		target.ImportPath, target.Dir, target.GoFiles = p.ImportPath, p.Dir, p.GoFiles
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range target.GoFiles {
		f, _ := parser.ParseFile(fset, filepath.Join(target.Dir, name), nil, parser.SkipObjectResolution)
		files = append(files, f)
	}
	lookup := func(path string) (io.ReadCloser, error) { return os.Open(exports[path]) }
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "gc", lookup), Error: func(error) {}}
	tpkg, _ := conf.Check(target.ImportPath, fset, files, info)
	return &typed{info: info, fset: fset, files: files, pkg: tpkg}, nil
}
