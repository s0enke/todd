package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang/golang"
)

type edit struct {
	at, del int
	ins     string
}

// Perturbed is one function's layout-only edit.
type Perturbed struct {
	File, Func, Kind string
	Line             int
}

var kinds = []string{"comment line", "blank line added", "blank line removed", "call wrapped", "statements joined"}

// perturb ROOT MAP OUT: layout-only edits, one per function, in every
// production file the map's units ran: in place under ROOT. OUT lists them.
// Each edit comes from go/ast offsets; todd's Go Shape then has to say
// every function body is the same.
func perturb(args []string) error {
	root, out := args[0], args[2]
	m, err := loadMap(args[1])
	if err != nil {
		return err
	}
	files := map[string]bool{}
	for _, u := range m.Units {
		for _, b := range u.Ran {
			if !strings.HasSuffix(b.File, "_test.go") {
				files[b.File] = true
			}
		}
	}
	var done []Perturbed
	next := 0
	byKind := map[string]int{}
	var bodies, layouts, same, funcs int
	for _, rel := range sortedKeys(files) {
		name := filepath.Join(root, rel)
		src, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return err
		}
		tf := fset.File(f.Package)
		p := &perturber{src: src, tf: tf}
		var edits []edit
		in, err := analyze(src, false)
		if err != nil {
			return err
		}
		i := 0
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			key := in.Funcs[i].Key
			i++
			if fn.Body == nil || len(fn.Body.List) == 0 {
				continue
			}
			for try := range kinds {
				k := (next + try) % len(kinds)
				es, line := p.try(k, fn)
				if es == nil {
					continue
				}
				edits = append(edits, es...)
				done = append(done, Perturbed{File: rel, Func: key, Kind: kinds[k], Line: line})
				byKind[kinds[k]]++
				next++
				break
			}
		}
		slices.SortFunc(edits, func(a, b edit) int { return b.at - a.at })
		res := src
		for _, e := range edits {
			res = slices.Concat(res[:e.at], []byte(e.ins), res[e.at+e.del:])
		}
		was, err := (golang.Go{}).Shape(src)
		if err != nil {
			return err
		}
		is, err := (golang.Go{}).Shape(res)
		if err != nil {
			return fmt.Errorf("%s after the edits: %w", rel, err)
		}
		if was.Skeleton != is.Skeleton || was.Imports != is.Imports || len(was.Funcs) != len(is.Funcs) {
			return fmt.Errorf("%s: skeleton, imports or function count changed", rel)
		}
		for k, a := range was.Funcs {
			b := is.Funcs[k]
			funcs++
			switch {
			case a.Body != b.Body:
				bodies++
				fmt.Printf("BODY CHANGED %s %s\n", rel, k)
			case a.Layout != b.Layout:
				layouts++
			default:
				same++
			}
		}
		if err := os.WriteFile(name, res, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("files edited %d, functions %d: body changed %d (must be 0), layout changed %d, untouched %d\n", len(files), funcs, bodies, layouts, same)
	fmt.Printf("edits %d by kind %v\n", len(done), byKind)
	b, _ := json.MarshalIndent(done, "", " ")
	if bodies > 0 {
		return fmt.Errorf("%d bodies changed", bodies)
	}
	return os.WriteFile(out, b, 0o644)
}

type perturber struct {
	src []byte
	tf  *token.File
}

func (p *perturber) line(pos token.Pos) int { return p.tf.PositionFor(pos, false).Line }

func (p *perturber) lineStart(line int) int { return p.tf.Offset(p.tf.LineStart(line)) }

// firstOnLine: only blanks lie before pos on its line.
func (p *perturber) firstOnLine(pos token.Pos) bool {
	return len(bytes.TrimSpace(p.src[p.lineStart(p.line(pos)):p.tf.Offset(pos)])) == 0
}

// lists are the statement lists under n, outermost first.
func lists(n ast.Node) [][]ast.Stmt {
	var out [][]ast.Stmt
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			out = append(out, n.List)
		case *ast.CaseClause:
			out = append(out, n.Body)
		case *ast.CommClause:
			out = append(out, n.Body)
		}
		return true
	})
	return out
}

func simple(s ast.Stmt) bool {
	switch s.(type) {
	case *ast.ExprStmt, *ast.AssignStmt, *ast.IncDecStmt:
		return true
	}
	return false
}

// try is the edit of kind k in fn, and the line it is on; nil: no place for it.
func (p *perturber) try(k int, fn *ast.FuncDecl) ([]edit, int) {
	switch k {
	case 0, 1: // a comment line or a blank line before a statement in the middle of the body
		s := fn.Body.List[len(fn.Body.List)/2]
		if !p.firstOnLine(s.Pos()) {
			return nil, 0
		}
		ins := "\t// spike 214: a comment line\n"
		if k == 1 {
			ins = "\n"
		}
		return []edit{{at: p.lineStart(p.line(s.Pos())), ins: ins}}, p.line(s.Pos())
	case 2: // an existing blank line before a statement goes
		for _, list := range lists(fn.Body) {
			for i := 1; i < len(list); i++ {
				l := p.line(list[i].Pos())
				if l-p.line(list[i-1].End()) < 2 {
					continue
				}
				from, to := p.lineStart(l-1), p.lineStart(l)
				if len(bytes.TrimSpace(p.src[from:to])) == 0 {
					return []edit{{at: from, del: to - from}}, l - 1
				}
			}
		}
	case 3: // a call's arguments on lines of their own
		var es []edit
		line := 0
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if es != nil || !ok || len(c.Args) == 0 || p.line(c.Lparen) != p.line(c.Rparen) {
				return es == nil
			}
			tail := string(p.src[p.tf.Offset(c.Args[len(c.Args)-1].End()):p.tf.Offset(c.Rparen)])
			if tail != "" && tail != "..." {
				return true
			}
			es = []edit{{at: p.tf.Offset(c.Lparen) + 1, ins: "\n"}, {at: p.tf.Offset(c.Rparen), ins: ",\n"}}
			line = p.line(c.Lparen)
			return false
		})
		return es, line
	case 4: // two simple statements on two lines become one line
		for _, list := range lists(fn.Body) {
			for i := 1; i < len(list); i++ {
				a, b := list[i-1], list[i]
				if !simple(a) || !simple(b) || p.line(a.Pos()) != p.line(a.End()) || p.line(b.Pos()) != p.line(b.End()) || p.line(b.Pos()) != p.line(a.End())+1 {
					continue
				}
				from, to := p.tf.Offset(a.End()), p.tf.Offset(b.Pos())
				if len(bytes.TrimSpace(p.src[from:to])) == 0 {
					return []edit{{at: from, del: to - from, ins: "; "}}, p.line(a.Pos())
				}
			}
		}
	}
	return nil, 0
}
