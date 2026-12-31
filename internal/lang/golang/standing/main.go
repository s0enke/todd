// Command standing is Go's standing answer (#852, Q102): for each asked
// line of the module that is part of a declaration (a const, var or type
// spec outside any function body; a struct field or interface method owns
// its own lines; a var's //go:embed directive and the files it embeds,
// Q105), the lines in function bodies that use what it declares, also
// through other declarations. A line it leaves out is one a test can run.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type line struct {
	File string
	Line int
}

type answer struct {
	File  string
	Line  int
	Lines []line
}

// todd embeds it and runs it in a shadow copy from the module root, the
// asked lines as JSON on stdin:
//
//	go run ./.todd-standing/main.go
//
// Without lines that decode it prints nothing on stdout, says why on stderr
// and exits with a code that is not 0 (Q148).
func main() {
	b, _ := io.ReadAll(os.Stdin) // an input that is cut short does not decode
	var asked []line
	if err := json.Unmarshal(b, &asked); err != nil {
		fmt.Fprintln(os.Stderr, "standing: the asked lines on stdin:", err)
		os.Exit(1)
	}
	_ = json.NewEncoder(os.Stdout).Encode(standing(asked))
}

// listed is the part of go list's JSON the helper reads.
type listed struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	EmbedFiles []string
	TestGoFiles, XTestGoFiles []string
	Export     string
	Module     *struct{ Main bool }
}

// decls is what the module declares and where it is used.
type decls struct {
	lines  map[types.Object][]line         // a declared object -> its declaration lines
	uses   map[types.Object][]line         // -> the body lines that use it
	passes map[types.Object][]types.Object // -> the declarations whose spec uses it
}

// standing answers asked for the module in the working dir.
func standing(asked []line) []answer {
	root, _ := os.Getwd()
	d := decls{map[types.Object][]line{}, map[types.Object][]line{}, map[types.Object][]types.Object{}}
	check(root, list(), d)
	byLine := map[line][]types.Object{}
	for o, ls := range d.lines {
		for _, l := range ls {
			byLine[l] = append(byLine[l], o)
		}
	}
	var out []answer
	for _, l := range asked {
		objs, ok := byLine[l]
		if !ok {
			continue // a line a test can run
		}
		by := []line{}
		for _, o := range objs {
			for _, u := range d.closure(o) {
				if !slices.Contains(by, u) {
					by = append(by, u)
				}
			}
		}
		slices.SortFunc(by, func(a, b line) int {
			return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
		})
		out = append(out, answer{l.File, l.Line, by})
	}
	return out
}

// closure: the body lines using o, and those using each declaration that
// uses o, transitively.
func (d decls) closure(o types.Object) []line {
	seen := map[types.Object]bool{}
	var out []line
	var walk func(types.Object)
	walk = func(o types.Object) {
		if seen[o] {
			return
		}
		seen[o] = true
		out = append(out, d.uses[o]...)
		for _, p := range d.passes[o] {
			walk(p)
		}
	}
	walk(o)
	return out
}

// list runs go list over the module and its deps, deps first. If it lists
// nothing, every asked line is left out: today's answer.
func list() []listed {
	stdout, _ := exec.Command("go", "list", "-e", "-json", "-export", "-deps", "./...").Output()
	var pkgs []listed
	dec := json.NewDecoder(bytes.NewReader(stdout))
	for p := (listed{}); dec.Decode(&p) == nil; p = (listed{}) {
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// fromSource imports the module's packages checked from source, so their
// objects are the same in every package that uses them; others from
// export data.
type fromSource struct {
	checked map[string]*types.Package
	gc      types.Importer
}

func (f fromSource) Import(path string) (*types.Package, error) {
	if p, ok := f.checked[path]; ok {
		return p, nil
	}
	return f.gc.Import(path)
}

// check type-checks the module's packages from source, in go list's
// order, and records their declarations; then each package with its test
// files, and its external tests, which no package imports (#854).
func check(root string, pkgs []listed, d decls) {
	fset := token.NewFileSet()
	exports := map[string]string{}
	for _, p := range pkgs {
		exports[p.ImportPath] = p.Export
	}
	imp := fromSource{map[string]*types.Package{}, importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) { return os.Open(exports[path]) })}
	conf := &types.Config{Importer: imp, Error: func(error) {}} // a test-only import has no export data: check on
	typed := func(path, dir string, embedded []string, names ...[]string) *types.Package {
		var files []*ast.File
		for _, name := range slices.Concat(names...) {
			f, _ := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution|parser.ParseComments) // go list read it
			files = append(files, f)
		}
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
		pkg, _ := conf.Check(path, fset, files, info)
		for _, f := range files {
			d.record(fset, root, dir, embedded, f, info)
		}
		return pkg
	}
	var module []listed
	for _, p := range pkgs {
		if p.Module == nil || !p.Module.Main {
			continue
		}
		imp.checked[p.ImportPath] = typed(p.ImportPath, p.Dir, p.EmbedFiles, p.GoFiles)
		module = append(module, p)
	}
	for _, p := range module {
		typed(p.ImportPath, p.Dir, p.EmbedFiles, p.GoFiles, p.TestGoFiles)
		typed(p.ImportPath+"_test", p.Dir, nil, p.XTestGoFiles)
	}
}

// record walks file f of dir, whose package embeds embedded: each
// top-level const, var or type spec's lines go to the objects it declares
// (a field's or interface method's lines to its own; a var's directive and
// files too); a use in a function body is a use line, a param or result
// type is used at the line the body starts (#1345), one elsewhere in a
// spec passes the spec's objects on.
func (d decls) record(fset *token.FileSet, root, dir string, embedded []string, f *ast.File, info *types.Info) {
	at := func(pos token.Pos) line {
		p := fset.Position(pos)
		rel, _ := filepath.Rel(root, p.Filename)
		return line{filepath.ToSlash(rel), p.Line}
	}
	used := func(n ast.Node) {
		if id, ok := n.(*ast.Ident); ok {
			d.uses[info.Uses[id]] = append(d.uses[info.Uses[id]], at(id.Pos())) // nil: no use, never asked
		}
	}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok {
			ast.Inspect(fd, func(n ast.Node) bool {
				used(n)
				return n != fd.Type && n != fd.Recv // a signature is no body
			})
			if fd.Body != nil { // a param or result type is used where the body starts (#1345)
				ast.Inspect(fd.Type, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						d.uses[info.Uses[id]] = append(d.uses[info.Uses[id]], at(fd.Body.Lbrace))
					}
					return true
				})
			}
			continue
		}
		g := decl.(*ast.GenDecl)
		for _, s := range g.Specs {
			own := d.declare(s, info, at)
			if v, ok := s.(*ast.ValueSpec); ok {
				d.embed(own, cmp.Or(v.Doc, g.Doc), at, root, dir, embedded)
			}
			ast.Inspect(s, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FuncLit:
					ast.Inspect(n.Body, func(n ast.Node) bool { used(n); return true })
					return false
				case *ast.Ident:
					d.passes[info.Uses[n]] = append(d.passes[info.Uses[n]], own...) // nil: no use, never walked
				}
				return true
			})
		}
	}
}

// embed: a //go:embed directive in doc is part of the declaration of own,
// and so is each line of the files of dir, of embedded, that its patterns
// name, or a dir they are in (Q105).
func (d decls) embed(own []types.Object, doc *ast.CommentGroup, at func(token.Pos) line, root, dir string, embedded []string) {
	if doc == nil {
		return
	}
	for _, c := range doc.List {
		args, ok := strings.CutPrefix(c.Text, "//go:embed ")
		if !ok {
			continue
		}
		pats := patterns(args)
		lines := []line{at(c.Pos())}
		for _, f := range embedded {
			if slices.ContainsFunc(pats, func(p string) bool { return names(p, f) }) {
				src, _ := os.ReadFile(filepath.Join(dir, f)) // go list found it
				rel, _ := filepath.Rel(root, filepath.Join(dir, f))
				var n int
				for range bytes.Lines(src) {
					n++
					lines = append(lines, line{filepath.ToSlash(rel), n})
				}
			}
		}
		for _, o := range own {
			d.lines[o] = append(d.lines[o], lines...)
		}
	}
}

// patterns are a //go:embed line's patterns: unquoted (double or back
// quotes), without all:, which only lets go list embed more.
func patterns(args string) []string {
	var out []string
	for args = strings.TrimSpace(args); args != ""; args = strings.TrimSpace(args) {
		var p string
		if q := args[0]; q == '"' || q == '`' {
			end := strings.IndexByte(args[1:], q) + 2
			p, _ = strconv.Unquote(args[:end])
			args = args[end:]
		} else {
			p, args, _ = strings.Cut(args, " ")
		}
		out = append(out, strings.TrimPrefix(p, "all:"))
	}
	return out
}

// names: pattern p names file f, or a dir f is in, whose files go list
// embeds.
func names(p, f string) bool {
	for ; f != "."; f = path.Dir(f) {
		if ok, _ := path.Match(p, f); ok {
			return true
		}
	}
	return false
}

// declare records the lines of what spec s declares, and returns it.
func (d decls) declare(s ast.Spec, info *types.Info, at func(token.Pos) line) []types.Object {
	var own []types.Object
	span := func(o types.Object, from, to token.Pos, skip []*ast.Field) {
		for l := at(from).Line; l <= at(to).Line; l++ {
			if !slices.ContainsFunc(skip, func(m *ast.Field) bool { return at(m.Pos()).Line <= l && l <= at(m.End()).Line }) {
				d.lines[o] = append(d.lines[o], line{at(from).File, l})
			}
		}
		own = append(own, o)
	}
	switch s := s.(type) {
	case *ast.ValueSpec:
		for _, n := range s.Names {
			span(info.Defs[n], s.Pos(), s.End(), nil)
		}
	case *ast.TypeSpec:
		inner := members(s.Type) // fields and methods own their lines
		span(info.Defs[s.Name], s.Pos(), s.End(), inner)
		for _, m := range inner {
			for _, n := range m.Names {
				span(info.Defs[n], m.Pos(), m.End(), nil)
			}
		}
	}
	return own
}

// members are a struct's fields or an interface's methods.
func members(t ast.Expr) []*ast.Field {
	switch t := t.(type) {
	case *ast.StructType:
		return t.Fields.List
	case *ast.InterfaceType:
		return t.Methods.List
	}
	return nil
}
