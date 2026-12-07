package main

import (
	"go/ast"
	"go/types"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeString renders a type as it must be written at a given site and reports
// whether it can be named there at all (#1105). A wrong name would break the
// schemata build, so a type that is not plainly nameable at the site falls back:
// a shadowed name, a function-local type, a dot or blank import qualifier, an
// unexported foreign type, an instantiated generic, a composite, and
// unsafe.Pointer.
func TestTypeString(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.25\n",
		"dep2/dep2.go": "package dep2\n\ntype T struct{}\n",
		"dep/dep.go": `package dep

import "example.com/m/dep2"

type secret struct{}

func Secret() secret { return secret{} }

func Make() dep2.T { return dep2.T{} }
`,
		"calc/calc.go": `package calc

import (
	"errors"
	"time"
	"unsafe"

	"example.com/m/dep"
)

type Celsius float64

type Dur = time.Duration

type List[T any] struct{}

var gx int

const kUntyped = 1 << 20

var (
	vInt     = int(0)
	vError   = errors.New("")
	vCelsius = Celsius(0)
	vDur     = time.Duration(0)
	vAlias   = Dur(0)
	vUnsafe  = unsafe.Pointer(&gx)
	vSlice   = []int{}
	vGeneric = List[int]{}
	vForeign = dep.Secret()
	vMake    = dep.Make()
)

func shadowInt(n int) {
	int := "s"
	_ = int
	_ = n + 1
}

func shadowCelsius(c Celsius) {
	Celsius := 1
	_ = Celsius
	_ = c + 1
}

func shadowTime(d time.Duration) {
	time := 1
	_ = time
	_ = d + 1
}

func shadowError(e error) {
	error := 1
	_ = error
	_ = (e)
}

func funcLocal() {
	type local int
	_ = local(0)
}
`,
		"calc/aliased.go": "package calc\n\nimport clk \"time\"\n\nvar vAliasedQual = clk.Duration(0)\n",
		"calc/dot.go":     "package calc\n\nimport . \"example.com/m/dep2\"\n\nvar vDot = T{}\n",
		"calc/ordered.go": `package calc

import (
	ers "errors"
	"time"
)

var _ = ers.New("")

var vOrdered = time.Duration(1)
`,
	})

	ti, err := typeInfo(root, "calc")
	if err != nil {
		t.Fatal(err)
	}

	isBinary := func(e ast.Expr) bool { _, ok := e.(*ast.BinaryExpr); return ok }
	isParen := func(e ast.Expr) bool { _, ok := e.(*ast.ParenExpr); return ok }
	isCall := func(e ast.Expr) bool { _, ok := e.(*ast.CallExpr); return ok }

	findv := func(name string) func() (ast.Expr, *ast.File) {
		return func() (ast.Expr, *ast.File) { return findVar(ti, name) }
	}
	findf := func(fn string, pred func(ast.Expr) bool) func() (ast.Expr, *ast.File) {
		return func() (ast.Expr, *ast.File) { return findInFunc(ti, fn, pred) }
	}

	rows := []struct {
		name   string
		find   func() (ast.Expr, *ast.File)
		want   string
		wantOK bool
	}{
		{"universe basic", findv("vInt"), "int", true},
		{"universe named", findv("vError"), "error", true},
		{"local named", findv("vCelsius"), "Celsius", true},
		{"imported named", findv("vDur"), "time.Duration", true},
		{"imported named after an aliased import", findv("vOrdered"), "time.Duration", true},
		{"alias to imported", findv("vAlias"), "time.Duration", true},
		{"aliased import qualifier", findv("vAliasedQual"), "clk.Duration", true},
		{"untyped", findv("kUntyped"), "", false},
		{"unsafe pointer", findv("vUnsafe"), "", false},
		{"composite slice", findv("vSlice"), "", false},
		{"instantiated generic", findv("vGeneric"), "", false},
		{"unexported foreign", findv("vForeign"), "", false},
		{"foreign package not imported here", findv("vMake"), "", false},
		{"dot import qualifier", findv("vDot"), "", false},
		{"shadowed universe basic", findf("shadowInt", isBinary), "", false},
		{"shadowed local named", findf("shadowCelsius", isBinary), "", false},
		{"shadowed import qualifier", findf("shadowTime", isBinary), "", false},
		{"shadowed universe named", findf("shadowError", isParen), "", false},
		{"function-local named", findf("funcLocal", isCall), "", false},
	}

	for _, r := range rows {
		expr, file := r.find()
		if expr == nil {
			t.Errorf("%s: expression not found in fixture", r.name)
			continue
		}
		tv, ok := ti.info.Types[expr]
		if !ok {
			t.Errorf("%s: expression has no recorded type", r.name)
			continue
		}
		got, gotOK := typeString(tv.Type, ti.pkg, file, expr)
		if got != r.want || gotOK != r.wantOK {
			t.Errorf("%s: typeString = %q, %v; want %q, %v", r.name, got, gotOK, r.want, r.wantOK)
		}
	}

	// An Invalid type is recorded when the checker swallows an error (#1105,
	// roborev 111); its name "invalid type" is in no scope, so rendering it
	// would break the schemata build. typeString must fall back.
	invExpr, invFile := findVar(ti, "vInt")
	if got, gotOK := typeString(types.Typ[types.Invalid], ti.pkg, invFile, invExpr); got != "" || gotOK {
		t.Errorf("invalid type: typeString = %q, %v; want %q, false", got, gotOK, "")
	}
}

func findVar(ti *typed, name string) (ast.Expr, *ast.File) {
	for _, f := range ti.files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if n.Name == name {
						return vs.Values[i], f
					}
				}
			}
		}
	}
	return nil, nil
}

func findInFunc(ti *typed, fn string, pred func(ast.Expr) bool) (ast.Expr, *ast.File) {
	for _, f := range ti.files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name.Name != fn {
				continue
			}
			var found ast.Expr
			ast.Inspect(fd, func(n ast.Node) bool {
				if found != nil {
					return false
				}
				if e, ok := n.(ast.Expr); ok && pred(e) {
					found = e
				}
				return true
			})
			return found, f
		}
	}
	return nil, nil
}
