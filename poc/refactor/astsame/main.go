// astsame: are two versions of a Go file the same program, up to formatting,
// comments and consistent renaming of function-local names (locals, params,
// results, labels)? Everything else (package-level names, methods, fields)
// must keep its name. PoC for todd refactor fast paths.
package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"reflect"
)

type side struct {
	fset *token.FileSet
	file *ast.File
	info *types.Info
	pkg  *types.Package
}

func load(path string) side {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse:", err)
		os.Exit(2)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("p", fset, []*ast.File{f}, info)
	if err != nil {
		fmt.Println("typecheck:", err)
		os.Exit(2)
	}
	return side{fset, f, info, pkg}
}

type cmp struct {
	a, b    side
	fwd     map[types.Object]types.Object
	bwd     map[types.Object]types.Object
	renames map[string]string
}

// local: declared inside a function (not package level, not a field or method).
func (c *cmp) local(s side, o types.Object) bool {
	switch o := o.(type) {
	case *types.Var:
		return !o.IsField() && o.Parent() != nil && o.Parent() != s.pkg.Scope() && o.Parent() != types.Universe
	case *types.Label:
		return true
	}
	return false
}

func obj(s side, id *ast.Ident) types.Object {
	if o := s.info.Defs[id]; o != nil {
		return o
	}
	return s.info.Uses[id]
}

func (c *cmp) ident(x, y *ast.Ident) error {
	ox, oy := obj(c.a, x), obj(c.b, y)
	if ox != nil && oy != nil && c.local(c.a, ox) && c.local(c.b, oy) {
		if m, ok := c.fwd[ox]; ok && m != oy {
			return fmt.Errorf("%s: %s renamed inconsistently", c.a.fset.Position(x.Pos()), x.Name)
		}
		if m, ok := c.bwd[oy]; ok && m != ox {
			return fmt.Errorf("%s: two names merged into %s", c.b.fset.Position(y.Pos()), y.Name)
		}
		c.fwd[ox], c.bwd[oy] = oy, ox
		if x.Name != y.Name {
			c.renames[x.Name] = y.Name
		}
		return nil
	}
	if x.Name != y.Name {
		return fmt.Errorf("%s: %s -> %s is not a local name", c.a.fset.Position(x.Pos()), x.Name, y.Name)
	}
	return nil
}

var (
	posType     = reflect.TypeOf(token.Pos(0))
	commentType = reflect.TypeOf(&ast.CommentGroup{})
	commentsTyp = reflect.TypeOf([]*ast.CommentGroup{})
	objType     = reflect.TypeOf(&ast.Object{})
	scopeType   = reflect.TypeOf(&ast.Scope{})
)

func (c *cmp) walk(x, y reflect.Value) error {
	if x.Type() != y.Type() {
		return fmt.Errorf("node kind differs: %s vs %s", x.Type(), y.Type())
	}
	switch x.Type() {
	case posType, commentType, commentsTyp, objType, scopeType:
		return nil
	}
	if x.Type() == reflect.TypeOf(&ast.Ident{}) {
		if x.IsNil() || y.IsNil() {
			if x.IsNil() != y.IsNil() {
				return fmt.Errorf("ident present on one side only")
			}
			return nil
		}
		return c.ident(x.Interface().(*ast.Ident), y.Interface().(*ast.Ident))
	}
	switch x.Kind() {
	case reflect.Pointer, reflect.Interface:
		if x.IsNil() || y.IsNil() {
			if x.IsNil() != y.IsNil() {
				return fmt.Errorf("node present on one side only (%s)", x.Type())
			}
			return nil
		}
		return c.walk(x.Elem(), y.Elem())
	case reflect.Struct:
		for i := range x.NumField() {
			if err := c.walk(x.Field(i), y.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Slice:
		if x.Len() != y.Len() {
			return fmt.Errorf("list length differs (%s: %d vs %d)", x.Type(), x.Len(), y.Len())
		}
		for i := range x.Len() {
			if err := c.walk(x.Index(i), y.Index(i)); err != nil {
				return err
			}
		}
	default:
		if !reflect.DeepEqual(x.Interface(), y.Interface()) {
			return fmt.Errorf("value differs: %v vs %v", x.Interface(), y.Interface())
		}
	}
	return nil
}

func main() {
	a, b := load(os.Args[1]), load(os.Args[2])
	c := &cmp{a, b, map[types.Object]types.Object{}, map[types.Object]types.Object{}, map[string]string{}}
	if err := c.walk(reflect.ValueOf(a.file), reflect.ValueOf(b.file)); err != nil {
		fmt.Println("DIFFERENT:", err)
		os.Exit(1)
	}
	fmt.Println("SAME", c.renames)
}
