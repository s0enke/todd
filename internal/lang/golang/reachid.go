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
// id hashes its own code, the top-level functions it calls or names,
// transitively, and the named imports they use, so an edit to another
// test's helper keeps it. Every id hashes what Go runs or reaches with no
// use in the code: the skeleton (types, vars, consts, directives), blank
// and dot imports, init, TestMain, methods (an interface or reflect calls
// them by name), what these use, and the test-only packages (Q93). A test
// in p_test hashes p's test code whole: its uses of p (export_test.go) do
// not resolve, as no package is imported. A //go:linkname directive names
// a function by its name: then every test's id hashes all test code
// (TestIDs). Not ok if a file does not parse.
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
	for name, fs := range files {
		clauseIDs(fset, name, fs, shapes, testOnly, ids)
	}
	return ids, true
}

// clauseIDs adds to ids the ids of the tests of package clause name, in
// files fs; shapes are the shapes of every clause's files.
func clauseIDs(fset *token.FileSet, name string, fs []*ast.File, shapes map[string][]lang.Shape, testOnly []lang.Shape, ids map[string]string) {
	r := reacher{info: &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}, funcs: map[types.Object]*ast.FuncDecl{}}
	conf := types.Config{Error: func(error) {}} // no importer: an import's uses stay unresolved
	_, _ = conf.Check(name, fset, fs, r.info)
	shared := map[string]bool{}
	for _, s := range shapes[name] {
		shared[s.Skeleton] = true
	}
	var gens []*ast.GenDecl
	for _, f := range fs {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				gens = append(gens, d)
			case *ast.FuncDecl:
				r.funcs[r.info.Defs[d.Name]] = d
			}
		}
	}
	for _, d := range gens {
		r.reach(d, shared)
		for _, spec := range d.Specs {
			if is, ok := spec.(*ast.ImportSpec); ok && is.Name != nil && (is.Name.Name == "_" || is.Name.Name == ".") {
				shared[is.Name.Name+" "+is.Path.Value] = true
			}
		}
	}
	var tests []*ast.FuncDecl
	for _, d := range r.funcs {
		switch {
		case d.Recv != nil || d.Name.Name == "init" || d.Name.Name == "TestMain":
			shared[funcPiece(d)] = true
			r.reach(d, shared)
		case isUnitKey(d.Name.Name):
			tests = append(tests, d)
		}
	}
	extra := whole(testOnly)
	if p, ok := strings.CutSuffix(name, "_test"); ok {
		extra += whole(shapes[p])
	}
	for _, d := range tests {
		pieces := maps.Clone(shared)
		pieces[funcPiece(d)] = true
		r.reach(d, pieces)
		ids[d.Name.Name] = hash([]byte(strings.Join(slices.Sorted(maps.Keys(pieces)), "\n") + "\n" + extra))
	}
}

// reacher finds what a package clause's code uses: info is its type check,
// funcs its function declarations by their object.
type reacher struct {
	info  *types.Info
	funcs map[types.Object]*ast.FuncDecl
}

// reach adds to pieces what n uses: the clause's functions, transitively,
// and the named imports. A node that is no identifier uses nothing.
func (r reacher) reach(n ast.Node, pieces map[string]bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		id, _ := n.(*ast.Ident)
		obj := r.info.Uses[id]
		if p, ok := obj.(*types.PkgName); ok {
			pieces[p.Name()+" "+p.Imported().Path()] = true
		}
		if d, ok := r.funcs[obj]; ok && !pieces[funcPiece(d)] {
			pieces[funcPiece(d)] = true
			r.reach(d, pieces)
		}
		return true
	})
}

// funcPiece is d's code without formatting and comments, hashed.
func funcPiece(d *ast.FuncDecl) string {
	var b bytes.Buffer
	code(&b, d)
	return hash(b.Bytes())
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
