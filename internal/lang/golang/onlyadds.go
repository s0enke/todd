package golang

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// TestFileEdit: what the edit from old to new changes in a _test.go file
// next to its Test functions (#298): the lines, in old, of the functions it
// changes or removes (helpers), the types and consts it changes or removes
// together with any old type it gives a method (decls; the old type an added
// alias stands for too, #1053), and whether it changes more than those and
// adds more than functions, types, consts, imports and methods of an added
// type (other). What runs before the tests (var, init, TestMain), a test
// that is no Test function (Example, Fuzz), how the file builds (//go:
// comments, blank and dot imports), a predeclared name shadowed and a
// changed import are other changes. A declaration's comments belong to it.
// An empty side (a new or a deleted file) is a file with the other side's
// package clause and nothing else (#1196); a deleted file's free comments
// go with it, as added ones do, but for directives and +build lines (#1538).
// A side whose positions a line directive remaps is other (roborev 1597).
func (Go) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	old, new, deleted := sides(old, new)
	was, err := nonTestParts(old)
	if err != nil {
		return lang.TestFileEdit{}, err
	}
	now, err := nonTestParts(new)
	if err != nil {
		return lang.TestFileEdit{}, err
	}
	return editBetween(old, new, was, now, deleted)
}

// sides are the two sides of an edit with an empty one filled in, and
// whether the edit deletes the file.
func sides(old []byte, new []byte) ([]byte, []byte, bool) {
	if len(old) == 0 { // a new file: one with the new one's package clause and nothing else (#1196)
		old = packageClause(new)
	}
	deleted := len(new) == 0
	if deleted { // a deleted file: likewise, with the old one's (#1196)
		new = packageClause(old)
	}
	return old, new, deleted
}

// editBetween is TestFileEdit's answer for the parts was of old and now of
// new: parts of one key are the same.
func editBetween(old []byte, new []byte, was nonTest, now nonTest, deleted bool) (lang.TestFileEdit, error) {
	e := lang.TestFileEdit{Helpers: map[int]bool{}}
	other := lang.TestFileEdit{Other: true}
	if remapped(old) || remapped(new) { // its lines can't be read: fail closed (roborev 1597)
		return other, nil
	}
	changed := map[string]bool{} // the changed or removed helpers, by funcKey
	decls := map[string]bool{}   // the types and consts it changes, removes or extends
	if !putRemoved(was, now, deleted, changed, e.Helpers, decls) {
		return other, nil
	}
	added, own, aliasOf := addedParts(now, was)
	addedSet := map[string]bool{}
	methoded := map[string][]string{} // each old type the edit only gives a method -> the method names it adds (#1054)
	onlyNames := true                 // the add is only names a test could call and methods on added types
	for _, n := range added {
		fn, ok := n.(*ast.FuncDecl)
		recv, old := "", false
		if ok && fn.Recv != nil {
			recv, old = extendedOldType(fn, own, aliasOf)
		}
		switch {
		case ok && changed[funcKey(fn)]: // a changed helper's new version
		case old: // a method extends an old type (maybe via an alias): a changed decl (#1053), one the flip fold may demote (#1054)
			decls[recv] = true
			methoded[recv] = append(methoded[recv], fn.Name.Name)
		case !addition(n, own):
			return other, nil
		default:
			if runsOnItsOwn(n) {
				onlyNames = false
			}
			if _, imp := n.(*ast.ImportSpec); imp && len(was.file.Decls) > 0 { // a new file has no test whose names it could rebind (#1196)
				e.Runs = true
			}
			for _, name := range addedNames(n) {
				addedSet[name] = true
			}
		}
	}
	e.Decls = slices.Sorted(maps.Keys(decls))
	e.Runs = e.Runs || !onlyNames
	if onlyNames { // anything that runs on its own takes effect unnamed, so it is judged
		e.Added = slices.Sorted(maps.Keys(addedSet))
		e.Methoded = methoded
	}
	return e, nil
}

// putRemoved puts the parts of was that now lacks: the helpers by funcKey
// into changed and by line into lines, the types and consts into decls.
// False: one of them is an other change.
func putRemoved(was, now nonTest, deleted bool, changed map[string]bool, lines map[int]bool, decls map[string]bool) bool {
	for text, nodes := range was.parts {
		for _, n := range nodes[min(len(now.parts[text]), len(nodes)):] {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if !helper(n) {
					return false
				}
				changed[funcKey(n)] = true
				for line := was.fset.Position(n.Pos()).Line; line <= was.fset.Position(n.End()).Line; line++ {
					lines[line] = true
				}
			case *ast.GenDecl: // a type, const or var: an import is a spec
				if n.Tok == token.VAR {
					return false
				}
				putNames(n, decls)
			case *ast.ImportSpec: // gone with the tests that used it: the build checks nothing else does (#484)
				if n.Name != nil && (n.Name.Name == "_" || n.Name.Name == ".") || imports(now, n.Path.Value) {
					return false
				}
			case *ast.Comment: // a deleted file's free comment runs nothing, as an added one; a directive or +build line does not (#1538, roborev 1591)
				if !deleted || directed(&ast.CommentGroup{List: []*ast.Comment{n}}) {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}

// putNames puts the names of the types and consts that n declares into decls.
func putNames(n *ast.GenDecl, decls map[string]bool) {
	for _, s := range n.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			decls[s.Name.Name] = true
		case *ast.ValueSpec:
			for _, id := range s.Names {
				decls[id.Name] = true
			}
		}
	}
}

// addedParts are the parts of now that was lacks, with the types among them
// and what the added aliases stand for.
func addedParts(now nonTest, was nonTest) ([]ast.Node, map[string]bool, map[string]string) {
	var added []ast.Node
	own := map[string]bool{}       // the added types, aliases included
	aliasOf := map[string]string{} // an added alias -> the type name it stands for
	for text, nodes := range now.parts {
		for _, n := range nodes[min(len(was.parts[text]), len(nodes)):] {
			added = append(added, n)
			if g, ok := n.(*ast.GenDecl); ok && g.Tok == token.TYPE {
				for _, s := range g.Specs {
					ts := s.(*ast.TypeSpec)
					own[ts.Name.Name] = true
					if id, ok := ts.Type.(*ast.Ident); ok && ts.Assign.IsValid() {
						aliasOf[ts.Name.Name] = id.Name
					}
				}
			}
		}
	}
	return added, own, aliasOf
}

// extendedOldType: the type an added method extends when that type is not new
// in this edit — an old type by the method's receiver, or an added alias of
// an old type — with true; otherwise "" and false. A method on a type the
// edit adds anew is reached only through that type, so it is not one; a
// receiver todd cannot name (a generic type) is told apart by no one (#1053).
func extendedOldType(fn *ast.FuncDecl, own map[string]bool, aliasOf map[string]string) (string, bool) {
	name := receiver(fn.Recv.List[0].Type)
	if name == "" {
		return "", false
	}
	if under, ok := aliasOf[name]; ok {
		name = under
	}
	if own[name] {
		return "", false
	}
	return name, true
}

// runsOnItsOwn: the added node takes effect without a test naming it, so an
// edit adding it is no unused addition (#1052): a var's initializer runs at
// package init, go test runs an Example or a Fuzz, and an alias can give an
// old type a new method (#675), which an old test that uses the type then
// runs. A helper, a new (non-alias) type, a const and a method on an added
// type do not; a method keeps its name, so helper is true for it (init and
// TestMain never reach here, they are other).
func runsOnItsOwn(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.FuncDecl:
		return !helper(n)
	case *ast.GenDecl:
		if n.Tok == token.VAR {
			return true
		}
		for _, s := range n.Specs {
			if t, ok := s.(*ast.TypeSpec); ok && t.Assign.IsValid() {
				return true
			}
		}
	}
	return false
}

// addedNames are the names a test could call that the added node n declares
// (#1052): a helper function, a type or a const. A method, a var, an
// example, init and TestMain are not names a test calls.
func addedNames(n ast.Node) []string {
	switch n := n.(type) {
	case *ast.FuncDecl:
		if n.Recv == nil && helper(n) {
			return []string{n.Name.Name}
		}
	case *ast.GenDecl:
		if n.Tok != token.TYPE && n.Tok != token.CONST {
			return nil
		}
		var names []string
		for _, s := range n.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				names = append(names, s.Name.Name)
			case *ast.ValueSpec:
				for _, id := range s.Names {
					names = append(names, id.Name)
				}
			}
		}
		return names
	}
	return nil
}

// imports: f imports path (quoted, as in the source), under any name.
func imports(f nonTest, path string) bool {
	for _, nodes := range f.parts {
		for _, n := range nodes {
			if s, ok := n.(*ast.ImportSpec); ok && s.Path.Value == path {
				return true
			}
		}
	}
	return false
}

// nonTest is a _test.go file but its tests, in parts by their text: the
// package clause (no node), each import, each other declaration with its
// comments, and each comment that belongs to no declaration.
type nonTest struct {
	fset     *token.FileSet
	parts    map[string][]ast.Node
	file     *ast.File
	comments ast.CommentMap // the file's, its tests' too
}

func nonTestParts(src []byte) (nonTest, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nonTest{}, err
	}
	comments := ast.NewCommentMap(fset, f, f.Comments)
	owned := map[*ast.CommentGroup]bool{} // a test's or a declaration's
	parts := map[string][]ast.Node{"package " + f.Name.Name: {nil}}
	add := func(n ast.Node) {
		var b strings.Builder
		_ = printer.Fprint(&b, fset, n) // a parsed node prints
		for _, g := range comments.Filter(n).Comments() {
			owned[g] = true
			for _, c := range g.List {
				b.WriteString("\n" + c.Text)
			}
		}
		parts[b.String()] = append(parts[b.String()], n)
	}
	for _, d := range f.Decls {
		if isTest(d) {
			for _, g := range comments.Filter(d).Comments() {
				owned[g] = true
			}
		} else if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			for _, s := range g.Specs {
				add(s)
			}
		} else {
			add(d)
		}
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if !owned[g] {
				parts[c.Text] = append(parts[c.Text], c)
			}
		}
	}
	return nonTest{fset: fset, parts: parts, file: f, comments: comments}, nil
}

// remapped says whether a line directive, of either form, moves a position
// in src, as go/token reads it: a node whose start or end with directives
// differs from the source's, the two positions a helper's lines are read
// from (roborev 1597, 1600, 1603). src parses: the
// caller has parsed it.
func remapped(src []byte) bool {
	fset := token.NewFileSet()
	f, _ := parser.ParseFile(fset, "", src, 0)
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		found = found || n != nil && (fset.PositionFor(n.Pos(), true) != fset.PositionFor(n.Pos(), false) || fset.PositionFor(n.End(), true) != fset.PositionFor(n.End(), false))
		return true
	})
	return found
}

// packageClause is src's package clause alone. If src has none, the name
// is empty and the clause does not parse.
func packageClause(src []byte) []byte {
	f, _ := parser.ParseFile(token.NewFileSet(), "", src, parser.PackageClauseOnly)
	return []byte("package " + f.Name.Name)
}

// helper: fn is a function the tests may call, not one that runs before
// them or is a test itself.
func helper(fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	return name != "init" && name != "TestMain" && !strings.HasPrefix(name, "Example") && !strings.HasPrefix(name, "Fuzz")
}

// funcKey names a function, a method with its receiver's type.
func funcKey(fn *ast.FuncDecl) string {
	if fn.Recv != nil {
		return receiver(fn.Recv.List[0].Type) + "." + fn.Name.Name
	}
	return fn.Name.Name
}

// addition: the added node n changes no old test; own are the added types.
// The package clause is never added: a new one goes with the old one.
func addition(n ast.Node, own map[string]bool) bool {
	switch n := n.(type) {
	case *ast.Comment:
		return !strings.HasPrefix(n.Text, "//go:")
	case *ast.ImportSpec:
		return n.Name == nil || n.Name.Name != "_" && n.Name.Name != "."
	case *ast.FuncDecl:
		if n.Recv != nil {
			return own[receiver(n.Recv.List[0].Type)]
		}
		return n.Name.Name != "init" && n.Name.Name != "TestMain" && !predeclared(n.Name)
	}
	g := n.(*ast.GenDecl)
	if g.Tok == token.VAR && calls(g) {
		return false // its initializer may run code at init (#985)
	}
	for _, s := range g.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			if predeclared(s.Name) {
				return false
			}
		case *ast.ValueSpec:
			for _, id := range s.Names {
				if predeclared(id) {
					return false
				}
			}
		}
	}
	return true
}

// receiver names the type of a method's receiver, or "" for a generic one.
func receiver(e ast.Expr) string {
	if s, ok := e.(*ast.StarExpr); ok {
		e = s.X
	}
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func predeclared(id *ast.Ident) bool {
	return types.Universe.Lookup(id.Name) != nil
}

// calls: n has a call in it. A conversion looks the same without types,
// so it counts as one (#985).
func calls(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		_, call := n.(*ast.CallExpr)
		found = found || call
		return !found
	})
	return found
}
