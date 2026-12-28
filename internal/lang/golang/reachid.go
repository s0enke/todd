package golang

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// ReachTestIDs is each test's id for the detection map from the test code
// it reaches (#699): srcs are a package dir's test files by path. A test's
// id hashes its own code, the top-level functions it calls or names and
// the methods of the types it names (an interface or reflect calls them by
// name), transitively, and the named imports they use, so an edit to
// another test's helper or fake keeps it. Every id hashes what Go runs or
// reaches with no use in the code: the skeleton (types, vars, consts,
// directives), blank and dot imports, init, TestMain, methods on a type no
// test file declares or one declared twice (ownerType), what the vars, the
// consts and these functions use, and the test-only packages (Q93). A test
// in p_test hashes p's test code whole: its uses of p (export_test.go) do
// not resolve, as no package is imported. A //go:linkname directive names
// a function by its name: then every test's id hashes all test code
// (TestIDs). An Example is a test here, and its id hashes its expected
// output too (#2132). Tests of one name in two package clauses share an
// id, which hashes both. Not ok if a file does not parse.
func (g Go) ReachTestIDs(srcs map[string]string, testOnly []lang.Shape) (map[string]string, bool) {
	fset := token.NewFileSet()
	files, shapes := map[string][]*ast.File{}, map[string][]lang.Shape{}
	var all []lang.Shape
	linked := false
	for _, path := range slices.Sorted(maps.Keys(srcs)) {
		f, err := parser.ParseFile(fset, path, srcs[path], parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return nil, false
		}
		s, _ := g.Shape([]byte(srcs[path])) // it parses
		files[f.Name.Name] = append(files[f.Name.Name], f)
		shapes[f.Name.Name] = append(shapes[f.Name.Name], s)
		all = append(all, s)
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				if strings.HasPrefix(c.Text, "//go:linkname ") {
					linked = true
				}
			}
		}
	}
	if linked {
		return g.TestIDs(all, testOnly), true
	}
	ids := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(files)) { // sorted: two clauses can share an id
		clauseIDs(fset, name, files[name], shapes, testOnly, ids)
	}
	return ids, true
}

// clauseIDs adds to ids the ids of the tests of package clause name, in
// files fs; shapes are the shapes of every clause's files.
func clauseIDs(fset *token.FileSet, name string, fs []*ast.File, shapes map[string][]lang.Shape, testOnly []lang.Shape, ids map[string]string) {
	r := reacher{info: &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Scopes: map[ast.Node]*types.Scope{}}, decls: map[types.Object][]declCode{}, seen: map[ast.Node]bool{}}
	conf := types.Config{Error: func(error) {}} // no importer: an import's uses stay unresolved
	_, _ = conf.Check(name, fset, fs, r.info)
	for _, f := range fs {
		ast.Inspect(f, func(n ast.Node) bool {
			// A name the check leaves out (a type argument of an unresolved
			// type, a second declaration for another build constraint) counts
			// as a use of the file's or the clause's declaration of that name;
			// at worst an id then hashes too much.
			if id, ok := n.(*ast.Ident); ok && r.info.Uses[id] == nil {
				if _, def := r.info.Defs[id]; !def {
					_, r.info.Uses[id] = r.info.Scopes[f].LookupParent(id.Name, token.NoPos)
				}
			}
			return true
		})
	}
	shared := map[string]bool{}
	for _, s := range shapes[name] {
		shared[s.Skeleton] = true
	}
	var gens []*ast.GenDecl
	var funcs []*ast.FuncDecl
	for _, f := range fs {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				gens = append(gens, d)
			case *ast.FuncDecl:
				funcs = append(funcs, d)
			}
		}
	}
	twice := map[types.Object]bool{} // the types declared more than once
	for _, d := range gens {
		for _, spec := range d.Specs {
			if ts, ok := spec.(*ast.TypeSpec); ok {
				obj := r.info.ObjectOf(ts.Name)
				r.decls[obj] = append(r.decls[obj], newDeclCode(ts))
				twice[obj] = len(r.decls[obj]) > 1
			}
			if is, ok := spec.(*ast.ImportSpec); ok && is.Name != nil && (is.Name.Name == "_" || is.Name.Name == ".") {
				shared[is.Name.Name+" "+is.Path.Value] = true
			}
		}
	}
	var always []declCode
	tests := map[string]types.Object{}
	for _, d := range funcs {
		obj, fn := r.info.ObjectOf(d.Name), newDeclCode(d)
		r.decls[obj] = append(r.decls[obj], fn)
		owner := ownerType(obj, twice)
		switch {
		case owner != nil:
			r.decls[owner] = append(r.decls[owner], fn)
		case d.Recv != nil || d.Name.Name == "init" || d.Name.Name == "TestMain":
			always = append(always, fn)
		case isUnitKey(d.Name.Name):
			tests[d.Name.Name] = obj
		}
	}
	for _, d := range gens {
		if d.Tok != token.TYPE { // what uses a type reaches its declaration
			r.reach(d, shared)
		}
	}
	for _, d := range always {
		r.add(d, shared)
	}
	extra := whole(testOnly)
	if p, ok := strings.CutSuffix(name, "_test"); ok {
		extra += whole(shapes[p])
	}
	inEvery := r.seen
	for test, obj := range tests {
		pieces := maps.Clone(shared)
		r.seen = maps.Clone(inEvery)
		for _, d := range r.decls[obj] {
			r.add(d, pieces)
		}
		if strings.HasPrefix(test, "Example") {
			for _, s := range shapes[name] { // declCode leaves out the expected output, a comment
				if fn, ok := s.Funcs[test]; ok {
					pieces[fn.Body] = true
				}
			}
		}
		// ids[test] is the id from an earlier clause's test of that name, "" if there is none.
		ids[test] = hash([]byte(ids[test] + strings.Join(slices.Sorted(maps.Keys(pieces)), "\n") + "\n" + extra))
	}
}

// ownerType is the type obj is a method of, its aliases resolved; nil for a
// plain function, for a method on a type the clause does not declare (a
// production type), for a function another file declares as a var (obj is the
// var), and for a method whose receiver names, itself or through an alias, one
// of twice, the types declared more than once: the type check knows the first
// declaration only.
func ownerType(obj types.Object, twice map[types.Object]bool) types.Object {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Signature().Recv() == nil {
		return nil
	}
	return declaredOnce(fn.Signature().Recv().Type(), twice)
}

// declaredOnce is the named type that t is, points to or is an alias of; nil
// if there is none, or if it or an alias on the way is one of twice.
func declaredOnce(t types.Type, twice map[types.Object]bool) types.Object {
	switch t := t.(type) {
	case *types.Pointer:
		return declaredOnce(t.Elem(), twice)
	case *types.Alias:
		if !twice[t.Obj()] {
			return declaredOnce(t.Rhs(), twice)
		}
	case *types.Named:
		if !twice[t.Obj()] {
			return t.Obj()
		}
	}
	return nil
}

// declCode is a declaration and its piece of an id: its code without
// formatting and comments, hashed once, as every use asks for it.
type declCode struct {
	node  ast.Node
	piece string
}

func newDeclCode(n ast.Node) declCode {
	var b bytes.Buffer
	code(&b, n)
	return declCode{node: n, piece: hash(b.Bytes())}
}

// reacher finds what a package clause's code uses: info is its type check,
// decls the code each object stands for: a function's declaration, a type's
// with its methods (an interface or reflect calls them by name, on a value
// of the type). seen holds the declarations walked, by node: two with the
// same code can use different imports.
type reacher struct {
	info  *types.Info
	decls map[types.Object][]declCode
	seen  map[ast.Node]bool
}

// reach adds to pieces what n uses: the clause's functions and types,
// transitively, and the named imports. A node that is no identifier uses
// nothing.
func (r reacher) reach(n ast.Node, pieces map[string]bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		id, _ := n.(*ast.Ident)
		obj := r.info.Uses[id]
		if p, ok := obj.(*types.PkgName); ok {
			pieces[p.Name()+" "+p.Imported().Path()] = true
		}
		for _, d := range r.decls[obj] {
			r.add(d, pieces)
		}
		return true
	})
}

// add adds to pieces the declaration d and what it uses, once.
func (r reacher) add(d declCode, pieces map[string]bool) {
	if !r.seen[d.node] {
		r.seen[d.node] = true
		pieces[d.piece] = true
		r.reach(d.node, pieces)
	}
}

// whole is shapes' code as TestIDs hashes it, every function included.
func whole(shapes []lang.Shape) string {
	var b strings.Builder
	for _, s := range shapes {
		b.WriteString(s.Skeleton + "\n" + s.Imports + "\n")
		for _, key := range slices.Sorted(maps.Keys(s.Funcs)) {
			b.WriteString(key + " " + s.Funcs[key].Body + "\n")
		}
	}
	return b.String()
}
