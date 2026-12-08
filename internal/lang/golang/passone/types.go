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
	"strconv"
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
	pl, err := listPkg(root, pkg)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range pl.goFiles {
		f, _ := parser.ParseFile(fset, filepath.Join(pl.dir, name), nil, parser.SkipObjectResolution)
		files = append(files, f)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: exportImporter(fset, pl.exports), Error: func(error) {}}
	tpkg, _ := conf.Check(pl.importPath, fset, files, info)
	return &typed{info: info, fset: fset, files: files, pkg: tpkg}, nil
}

// pkgList is a package as `go list` describes it (#1105): its import path, its
// directory, its production Go files, and the compiled export file of every
// dependency for the gc importer.
type pkgList struct {
	importPath, dir string
	goFiles         []string
	exports         map[string]string
}

// listPkg runs `go list -deps -export` for pkg under root (#1105). go list
// honours the build tags in GOFLAGS and lists only the production files, so the
// files and types are the one build's (#1119). go list lists the named package
// last; it has validated the JSON and the files, so a decode there cannot fail.
func listPkg(root, pkg string) (*pkgList, error) {
	cmd := exec.Command("go", "list", "-deps", "-export", "-json=ImportPath,Export,Dir,GoFiles", "./"+pkg)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	pl := &pkgList{exports: map[string]string{}}
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p struct {
			ImportPath, Export, Dir string
			GoFiles                 []string
		}
		_ = dec.Decode(&p)
		if p.Export != "" {
			pl.exports[p.ImportPath] = p.Export
		}
		pl.importPath, pl.dir, pl.goFiles = p.ImportPath, p.Dir, p.GoFiles
	}
	return pl, nil
}

// exportImporter is the gc importer that reads each dependency's compiled export
// file from exports, the source importer being 0.7-2s per package (#1105).
func exportImporter(fset *token.FileSet, exports map[string]string) types.Importer {
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})
}

// exprType classifies the mutation site node into the type a typed closure must
// return, or the reason the planner cannot switch it (#1105). The reasons come
// from go/types: an expression with no recorded type (a package qualifier), a
// type expression, an untyped expression, a multi-value expression, an
// addressable expression whose address a closure would not preserve, a constant
// operand of a constant expression that must keep folding, and a type with no
// name in scope. parent is node's parent in the file, for the constant check.
func (t *typed) exprType(file *ast.File, node ast.Expr, parent ast.Node) (string, string) {
	tv, ok := t.info.Types[node]
	if !ok {
		return "", "untyped expression"
	}
	if tv.IsType() {
		return "", "type expression"
	}
	if b, ok := tv.Type.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
		return "", "untyped expression"
	}
	if _, ok := tv.Type.(*types.Tuple); ok {
		return "", "multi-value expression"
	}
	if tv.Addressable() {
		return "", "addressable expression"
	}
	if pe, _ := parent.(ast.Expr); t.info.Types[pe].Value != nil {
		return "", "constant operand of a constant expression"
	}
	s, ok := typeString(tv.Type, t.pkg, file, node)
	if !ok {
		return "", "unnameable type"
	}
	return s, ""
}

// typeString renders t as it must be written at site and reports whether t can
// be named there (#1105). A wrong name would make the generated schemata fail
// to compile, so when a name is not plainly usable at the site the type falls
// back. A basic type is nameable when its name still resolves to that universe
// type at the site; an untyped, invalid, or unsafe.Pointer basic has no name in
// scope and falls back. A named type is its bare name when it is the universe's
// or the local package's and that name still resolves to it at the site, and a
// qualified name when it is an exported type of a package the file imports under
// a qualifier that resolves to that import. Instantiated generics and composites
// fall back.
func typeString(t types.Type, pkg *types.Package, file *ast.File, site ast.Node) (string, bool) {
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		name := t.Name()
		if resolves(pkg, site.Pos(), name, types.Universe.Lookup(name)) {
			return name, true
		}
	case *types.Named:
		return namedString(t, pkg, file, site)
	}
	return "", false
}

// namedString renders a named type at site (#1105). The universe's and the
// local package's types are their bare name when it still resolves to them
// there; a function-local type is never named, as its name is out of scope at
// the generated site. An exported type of another package is qualified when the
// file imports that package under a usable qualifier.
func namedString(t *types.Named, pkg *types.Package, file *ast.File, site ast.Node) (string, bool) {
	if t.TypeArgs().Len() > 0 {
		return "", false
	}
	o := t.Obj()
	switch {
	case o.Pkg() == nil:
		if resolves(pkg, site.Pos(), o.Name(), o) {
			return o.Name(), true
		}
	case o.Pkg() == pkg:
		if o.Parent() == pkg.Scope() && resolves(pkg, site.Pos(), o.Name(), o) {
			return o.Name(), true
		}
	case o.Exported():
		if name, ok := qualifier(pkg, file, site, o.Pkg()); ok {
			return name + "." + o.Name(), true
		}
	}
	return "", false
}

// resolves reports whether name, written at pos, denotes want there (#1105). A
// want of nil is never resolved to: a name the universe does not define, such as
// an untyped or invalid basic's, is not nameable. A local that shadows a
// package-level or universe name would change its meaning, so it does not
// resolve either.
func resolves(pkg *types.Package, pos token.Pos, name string, want types.Object) bool {
	if want == nil {
		return false
	}
	_, obj := pkg.Scope().Innermost(pos).LookupParent(name, pos)
	return obj == want
}

// qualifier returns the name under which file imports imp, when that name still
// resolves to the import at site (#1105): a dot or blank import gives no usable
// qualifier, and a shadowing local changes the name's meaning, so both fall back.
func qualifier(pkg *types.Package, file *ast.File, site ast.Node, imp *types.Package) (string, bool) {
	name := importName(file, imp)
	_, obj := pkg.Scope().Innermost(site.Pos()).LookupParent(name, site.Pos())
	if _, ok := obj.(*types.PkgName); !ok {
		return "", false
	}
	return name, true
}

// importName returns the name file uses for the import of imp, or "" when file
// does not import it (#1105). A blank or dot import yields "_" or ".", which is
// not a usable qualifier.
func importName(file *ast.File, imp *types.Package) string {
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path != imp.Path() {
			continue
		}
		if spec.Name == nil {
			return imp.Name()
		}
		return spec.Name.Name
	}
	return ""
}
