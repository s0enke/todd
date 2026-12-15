package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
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
	return typedOf(pl), nil
}

// typedOf type-checks the listed package pl from its dependencies' export data,
// as typeInfo does, for a caller that has listed it already (#1105).
func typedOf(pl *pkgList) *typed {
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range pl.goFiles {
		f, _ := parser.ParseFile(fset, filepath.Join(pl.dir, name), nil, parser.SkipObjectResolution)
		files = append(files, f)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: exportImporter(fset, pl.exports), Error: func(error) {}}
	checked, _ := conf.Check(pl.importPath, fset, files, info)
	return &typed{info: info, fset: fset, files: files, pkg: checked}
}

// exprType classifies the mutation site node into the type a typed closure must
// return, or the reason the planner cannot switch it (#1105). The reasons come
// from go/types: an expression with no recorded type (a package qualifier), a
// type expression, an untyped expression, a multi-value expression, an
// addressable expression whose address a closure would not preserve, a constant
// operand of a constant expression that must keep folding, a constant key of a
// composite literal or a constant case value (an index must be constant, a
// duplicate map key or case must stay a compile error), a constant operand Go
// checks at compile time (checkedOperand), and a type with no name in scope.
// parent is node's parent in the file, for the constant check.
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
	if kv, ok := parent.(*ast.KeyValueExpr); ok && kv.Key == node && tv.Value != nil {
		return "", "constant context"
	}
	if _, ok := parent.(*ast.CaseClause); ok && tv.Value != nil {
		return "", "constant context"
	}
	if tv.Value != nil && t.checkedOperand(parent, node) {
		return "", "constant context"
	}
	s, ok := typeString(tv.Type, t.pkg, file, node)
	if !ok {
		return "", "unnameable type"
	}
	return s, ""
}

// checkedOperand reports whether node, a child of parent, is an operand Go
// checks at compile time when it is constant (#1105): an index or slice bound
// (out of range or negative), or the right operand of a division, remainder or
// shift (zero, or a negative count), plain or in an assignment. A map key has
// no bound to check (roborev 591).
func (t *typed) checkedOperand(parent ast.Node, node ast.Expr) bool {
	var op token.Token
	switch p := parent.(type) {
	case *ast.IndexExpr:
		// an operand go/types did not type (one a cgo file declares) is
		// not known to be a map, so its constant index counts as checked
		tx := t.info.Types[p.X].Type
		isMap := false
		if tx != nil {
			_, isMap = tx.Underlying().(*types.Map)
		}
		return node != p.X && !isMap
	case *ast.SliceExpr:
		return node != p.X
	case *ast.BinaryExpr:
		if node != p.Y {
			return false
		}
		op = p.Op
	case *ast.AssignStmt:
		op = p.Tok
	}
	switch op {
	case token.QUO, token.REM, token.SHL, token.SHR, token.QUO_ASSIGN, token.REM_ASSIGN, token.SHL_ASSIGN, token.SHR_ASSIGN:
		return true
	}
	return false
}

// typeAt is exprType's verdict for the site in the file named base whose byte
// range is [start, end) (#1105). The planner parses the same bytes on its own,
// so the site is found here by its range: the deepest expression that spans
// exactly it, with its parent for the constant check.
func (t *typed) typeAt(base string, start, end int) (string, string) {
	for _, f := range t.files {
		if filepath.Base(t.fset.File(f.Pos()).Name()) != base {
			continue
		}
		off := func(p token.Pos) int { return t.fset.Position(p).Offset }
		var node ast.Expr
		var parent ast.Node
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if e, ok := n.(ast.Expr); ok && off(n.Pos()) == start && off(n.End()) == end {
				node, parent = e, stack[len(stack)-1]
			}
			stack = append(stack, n)
			return true
		})
		if node == nil {
			return "", "no expression at the site"
		}
		return t.exprType(f, node, parent)
	}
	return "", "no type info for the file"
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
