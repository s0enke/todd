package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

// site is one mutant's switch site: the byte range of the original file the
// switch replaces, the mutated text for the switch's case, and, for an
// expression site, the result type of the closure that holds the switch.
type site struct {
	n          int
	kind       string // expr | stmt | block | clause
	start, end int
	mutated    string
	typ        string
}

// group is the sites that share one switch: the mutants at the same place,
// which the default (the original) is restored for. children are the groups
// inside its place, switched in its original (#1251).
type group struct {
	kind       string
	start, end int
	typ        string
	sites      []*site
	children   []*group
}

// nest arranges groups into a tree by their places (#1251): each goes under
// the smallest group whose place holds it, in source order, and the rest
// are the top. Of two groups at the same place, the wider kind holds the
// other (outer first in kinds). The groups must not partly overlap.
func nest(groups []*group) []*group {
	kinds := []string{"block", "clause", "stmt", "expr"}
	sorted := slices.Clone(groups)
	slices.SortStableFunc(sorted, func(a, b *group) int {
		return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(b.end, a.end), cmp.Compare(slices.Index(kinds, a.kind), slices.Index(kinds, b.kind)))
	})
	var top, open []*group // open: the groups holding the next one, outermost first
	for _, g := range sorted {
		for len(open) > 0 && g.end > open[len(open)-1].end {
			open = open[:len(open)-1]
		}
		if len(open) == 0 {
			top = append(top, g)
		} else {
			parent := open[len(open)-1]
			parent.children = append(parent.children, g)
		}
		open = append(open, g)
	}
	return top
}

// groupsOf collects sites by their place into one group each, in source
// order: mutants at the same place share a switch.
func groupsOf(sites []*site) []*group {
	byKey := map[[3]any]*group{}
	var gs []*group
	for _, s := range sites {
		k := [3]any{s.kind, s.start, s.end}
		g, ok := byKey[k]
		if !ok {
			g = &group{kind: s.kind, start: s.start, end: s.end, typ: s.typ}
			byKey[k] = g
			gs = append(gs, g)
		}
		g.sites = append(g.sites, s)
	}
	return gs
}

// render is src[a:b] with each group's place switched, the groups in source
// order and not overlapping; a group's original has its children switched
// (#1251).
func render(src []byte, a, b int, groups []*group) string {
	var out strings.Builder
	pos := a
	for _, g := range groups {
		out.Write(src[pos:g.start])
		out.WriteString(wrap(g, render(src, g.start, g.end, g.children)))
		pos = g.end
	}
	out.Write(src[pos:b])
	return out.String()
}

// wrap is g's place switched on toddMutant, with orig the original text the
// default restores. An expression becomes a called closure that returns the
// mutated value for its case; a statement, block or clause becomes an
// if/else chain, and a block or clause is set off by its own newlines so it
// stays a run of statements.
func wrap(g *group, orig string) string {
	var w strings.Builder
	switch g.kind {
	case "expr":
		fmt.Fprintf(&w, "func() %s {\nswitch toddMutant {\n", g.typ)
		for _, s := range g.sites {
			fmt.Fprintf(&w, "case %d:\nreturn %s\n", s.n, s.mutated)
		}
		fmt.Fprintf(&w, "}\nreturn %s\n}()", orig)
	default:
		if g.kind != "stmt" {
			w.WriteString("\n")
		}
		for i, s := range g.sites {
			if i > 0 {
				w.WriteString(" else ")
			}
			fmt.Fprintf(&w, "if toddMutant == %d {\n%s\n}", s.n, s.mutated)
		}
		fmt.Fprintf(&w, " else {\n%s\n}", orig)
		if g.kind != "stmt" {
			w.WriteString("\n")
		}
	}
	return w.String()
}

// trim is the common prefix length p and common suffix length s of a and b,
// with s capped so the prefix and suffix do not overlap in either. The
// changed range is a[p:len(a)-s] against b[p:len(b)-s].
func trim(a, b []byte) (p, s int) {
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	return p, s
}

// innermost is the smallest node of file whose byte range [off(Pos), off(End))
// holds the whole changed range [lo, hi), or nil if none does. The walk keeps
// the last holder it meets, which is the deepest, since a child is visited
// after its parent and a node holds the range only if it contains it.
func innermost(file *ast.File, lo, hi int, fset *token.FileSet) ast.Node {
	off := func(p token.Pos) int { return fset.Position(p).Offset }
	var best ast.Node
	ast.Inspect(file, func(n ast.Node) bool {
		if n != nil && off(n.Pos()) <= lo && off(n.End()) >= hi {
			best = n
		}
		return true
	})
	return best
}

// switchableStmt is true for a statement the planner can wrap in an if/else on
// toddMutant. A short variable declaration, a declaration, a label, or a block
// or clause is not: wrapping it would move a binding's scope or break its role.
// A statement outside a statement list is not either (inStmtList): a header
// slot holds a simple statement, which the if/else is not. An unswitchable
// statement falls back to its own overlay build.
func switchableStmt(file *ast.File, s ast.Stmt) bool {
	if !inStmtList(file, s) {
		return false
	}
	switch s := s.(type) {
	case *ast.AssignStmt:
		return s.Tok != token.DEFINE
	case *ast.DeclStmt, *ast.LabeledStmt, *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
		return false
	}
	return true
}

// inStmtList is true when node is an element of a statement list — a block's
// statements, or a case or comm clause's body — where the grammar takes a
// statement and the if/else the planner wraps a switched statement in fits. A
// statement in any other position — a for, if, switch, type-switch or select
// header slot, or a labeled statement's body — falls back to its own build.
// The allowlist fails closed: a position no case lists is not switchable, so
// it cannot break the one-build.
func inStmtList(file *ast.File, node ast.Stmt) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		var list []ast.Stmt
		switch n := n.(type) {
		case *ast.BlockStmt:
			list = n.List
		case *ast.CaseClause:
			list = n.Body
		case *ast.CommClause:
			list = n.Body
		}
		if slices.Contains(list, node) {
			found = true
		}
		return true
	})
	return found
}

// reparsesStmt is true if text is a valid statement body. The planner switches
// a statement site only when the mutant text re-parses as a statement, so a
// mis-sliced range falls back to its own overlay instead of breaking the
// one-build package. An expression site re-parses through parser.ParseExpr,
// which also yields the node boolExpr reads.
func reparsesStmt(text string) bool {
	_, err := parser.ParseFile(token.NewFileSet(), "x.go", "package p\nfunc _() {\n"+text+"\n}\n", 0)
	return err == nil
}

// mutantVar is the source of the file the planner adds to a switched package:
// the toddMutant variable the rendered switches read, set once from the
// TODD_MUTANT the helper exports for the mutant it is running.
func mutantVar(pkg string) string {
	return fmt.Sprintf("package %s\n\nimport (\n\t\"os\"\n\t\"strconv\"\n)\n\nvar toddMutant, _ = strconv.Atoi(os.Getenv(\"TODD_MUTANT\"))\n", pkg)
}

// mutantOverlay is one mutant's number and the overlay of the file it mutates:
// the file's full source with that mutant's diff applied, as core ships it.
type mutantOverlay struct {
	n       int
	overlay []byte
}

// fallbackKind is why a mutant falls back to a build of its own (#1165).
type fallbackKind string

// fallback is a mutant the planner did not switch into the file, by its number
// and the reason; the helper builds it from its own overlay instead.
type fallback struct {
	n      int
	reason fallbackKind
}

// switchFile is the schemata source of one production file and the mutants of
// it that fell back: each mutant's overlay is a switch site where siteOf can
// place it and it does not overlap a kept site; the kept sites are rendered
// into the original, the rest fall back with their reason. A file that does not
// parse switches nothing, and every mutant of it falls back.
func switchFile(orig []byte, mutants []mutantOverlay) (string, []fallback) {
	return switchFileTyped(orig, mutants, nil)
}

// exprTyper gives the closure type of the expression site at the byte range
// [start, end) of the file, or the reason it has none (#1105).
type exprTyper func(start, end int) (typ, reason string)

// switchFileTyped is switchFile with typer giving each non-boolean expression
// site its closure type (#1105); a nil typer falls them back, as the first cut.
func switchFileTyped(orig []byte, mutants []mutantOverlay, typer exprTyper) (string, []fallback) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", orig, 0)
	if err != nil {
		var fbs []fallback
		for _, m := range mutants {
			fbs = append(fbs, fallback{m.n, "file does not parse"})
		}
		return string(orig), fbs
	}
	var sites []*site
	var fbs []fallback
	for _, m := range mutants {
		s, reason := siteOfTyped(m.n, orig, m.overlay, file, fset, typer)
		if reason != "" {
			fbs = append(fbs, fallback{m.n, fallbackKind(reason)})
			continue
		}
		sites = append(sites, s)
	}
	kept, dropped := keep(sites)
	for _, d := range dropped {
		fbs = append(fbs, fallback{d.n, "overlapping site"})
	}
	return render(orig, 0, len(orig), groupsOf(kept)), fbs
}

// keep partitions sites into those the planner switches and those that fall
// back. Sites are taken smallest span first; each is kept when it overlaps no
// site kept so far, and falls back otherwise. Sites at the same place share one
// switch and are all kept. Smallest first means a site contained in another is
// kept and the one around it falls back, so a block or clause switches only
// when no smaller site inside it is switched. The kept sites are returned in
// source order, the earliest (start, end) first, for render; the input is left
// in its original order.
func keep(sites []*site) (kept, dropped []*site) {
	bySpan := slices.Clone(sites)
	slices.SortStableFunc(bySpan, func(a, b *site) int {
		return cmp.Or(cmp.Compare(a.end-a.start, b.end-b.start), cmp.Compare(a.start, b.start))
	})
	for _, s := range bySpan {
		overlaps := slices.ContainsFunc(kept, func(k *site) bool {
			samePlace := k.start == s.start && k.end == s.end
			return !samePlace && s.start < k.end && k.start < s.end
		})
		if overlaps {
			dropped = append(dropped, s)
			continue
		}
		kept = append(kept, s)
	}
	slices.SortStableFunc(kept, func(a, b *site) int {
		return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end))
	})
	return kept, dropped
}

// inner is the statement-list range of a block or clause — between a block's
// braces, or after a case clause's colon — with ok true for those two node
// kinds and false for any other. A block or clause site switches its statement
// list, keeping the braces or the case header the grammar needs around it.
func inner(n ast.Node) (lo, hi token.Pos, ok bool) {
	switch n := n.(type) {
	case *ast.BlockStmt:
		return n.Lbrace + 1, n.Rbrace, true
	case *ast.CaseClause:
		return n.Colon + 1, n.End(), true
	}
	return lo, hi, false
}

// siteOf is the switch site for the mutant numbered n, whose overlay is mut
// against the original file, parsed as file (orig is unused: the site comes from
// the trees, not a byte compare). It walks the original and overlay parse trees
// to the deepest pair that holds the change and classifies the original node
// there. A block or clause pair switches its inner statement list. The second
// return is the reason the mutant is not switchable, for the fallback metrics.
func siteOf(n int, orig, mut []byte, file *ast.File, fset *token.FileSet) (*site, string) {
	return siteOfTyped(n, orig, mut, file, fset, nil)
}

// siteOfTyped is siteOf with typer for a non-boolean expression site (#1105).
func siteOfTyped(n int, orig, mut []byte, file *ast.File, fset *token.FileSet, typer exprTyper) (*site, string) {
	fsetMut := token.NewFileSet()
	fileMut, err := parser.ParseFile(fsetMut, "x.go", mut, 0)
	if err != nil {
		return nil, "overlay does not parse"
	}
	path := sitePath(file, fileMut)
	last := path[len(path)-1]
	off := func(pos token.Pos) int { return fset.Position(pos).Offset }
	offMut := func(pos token.Pos) int { return fsetMut.Position(pos).Offset }
	lo, hi := last.a.Pos(), last.a.End()
	loMut, hiMut := last.b.Pos(), last.b.End()
	if il, ih, ok := inner(last.a); ok {
		ilMut, ihMut, okMut := inner(last.b)
		if !okMut {
			return nil, "block or clause changed kind"
		}
		lo, hi = il, ih
		loMut, hiMut = ilMut, ihMut
	}
	start, end := off(lo), off(hi)
	mutated := string(mut[offMut(loMut):offMut(hiMut)])
	var typeOf func() (string, string)
	if typer != nil {
		typeOf = func() (string, string) { return typer(start, end) }
	}
	kind, typ, reason := classifyTyped(file, last.a, mutated, typeOf)
	if reason != "" {
		return nil, reason
	}
	return &site{n: n, kind: kind, start: start, end: end, mutated: mutated, typ: typ}, ""
}

// classify is the switch kind and closure type for an original node with its
// mutant text, or the reason it is not switchable. An expression switches as
// bool when it re-parses and the first cut can read it as bool; a plain
// statement switches when its text re-parses; everything else falls back, which
// the reason records for the fallback metrics.
func classify(file *ast.File, node ast.Node, mutated string) (kind, typ, reason string) {
	return classifyTyped(file, node, mutated, nil)
}

// classifyTyped is classify with typeOf giving a non-boolean expression site its
// closure type or the reason it has none (#1105); nil falls it back.
func classifyTyped(file *ast.File, node ast.Node, mutated string, typeOf func() (string, string)) (kind, typ, reason string) {
	switch node := node.(type) {
	case ast.Expr:
		repl, err := parser.ParseExpr(mutated)
		if err != nil {
			return "", "", "replacement is not an expression"
		}
		if reason := exprContext(file, node); reason != "" {
			return "", "", reason
		}
		if !boolExpr(file, node, repl) {
			if typeOf == nil {
				return "", "", "non-boolean expression"
			}
			typ, reason := typeOf()
			if reason != "" {
				return "", "", reason
			}
			return "expr", typ, ""
		}
		return "expr", "bool", ""
	case *ast.BlockStmt:
		return listSite("block", mutated)
	case *ast.CaseClause:
		return listSite("clause", mutated)
	case ast.Stmt:
		if !switchableStmt(file, node) {
			if !inStmtList(file, node) {
				return "", "", "statement in a header slot"
			}
			return "", "", "unswitchable statement"
		}
		if !reparsesStmt(mutated) {
			return "", "", "replacement is not a statement"
		}
		return "stmt", "", ""
	}
	return "", "", "unsupported node"
}

// listSite classifies a block or clause whose statement list a mutant rewrites:
// the kind, or the reason it falls back when the mutant text does not re-parse
// as a statement list, so a mis-sliced range builds on its own overlay instead
// of breaking the one-build package. A rewrite that re-parses but does not
// compile is the type check's to prune, not the planner's.
func listSite(kind, mutated string) (k, typ, reason string) {
	if !reparsesStmt(mutated) {
		return "", "", "replacement is not a statement list"
	}
	return kind, "", ""
}

// boolExpr is the first cut's rule for switching an expression site as bool
// without types: the original is syntactically bool, its replacement is, or the
// language forces the site to bool. Any other expression falls back, to switch
// once go/types gives its result type.
func boolExpr(file *ast.File, node, repl ast.Expr) bool {
	return isBool(node) || isBool(repl) || inBoolContext(file, node)
}

// isBool is true for a syntactically boolean expression — a comparison or
// logical binary expression, or a negation — which the planner switches
// without types, since its closure returns bool.
func isBool(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.BinaryExpr:
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return true
		}
	case *ast.UnaryExpr:
		return e.Op == token.NOT
	}
	return false
}

// inBoolContext is true for an expression the language forces to bool whatever
// its own syntax: the condition of an if or for, or an operand of &&, || or !.
func inBoolContext(file *ast.File, node ast.Node) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IfStmt:
			if n.Cond == node {
				found = true
			}
		case *ast.ForStmt:
			if n.Cond == node {
				found = true
			}
		case *ast.BinaryExpr:
			if (n.Op == token.LAND || n.Op == token.LOR) && (n.X == node || n.Y == node) {
				found = true
			}
		case *ast.UnaryExpr:
			if n.Op == token.NOT && n.X == node {
				found = true
			}
		}
		return true
	})
	return found
}

// exprContext is the reason an expression at node cannot switch whatever its
// result type: the switch's closure is not a constant and is called at run
// time (#1105). A constant position does not build, and a go or defer call's
// arguments would move from the statement to the switch's call. Empty means the
// context is fine.
func exprContext(file *ast.File, node ast.Node) string {
	if inConstantContext(file, node) {
		return "constant context"
	}
	if isGoDeferCall(file, node) {
		return "go/defer call"
	}
	return ""
}

// inConstantContext is true for an expression in a constant-only position — the
// value of a const declaration, or an array length — where a called closure is
// not a constant and the package does not build.
func inConstantContext(file *ast.File, node ast.Node) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GenDecl:
			if n.Tok == token.CONST {
				for _, spec := range n.Specs {
					for _, v := range spec.(*ast.ValueSpec).Values {
						if contains(v, node) {
							found = true
						}
					}
				}
			}
		case *ast.ArrayType:
			if n.Len != nil && contains(n.Len, node) {
				found = true
			}
		}
		return true
	})
	return found
}

// isGoDeferCall is true when node is the call of a go or defer statement, whose
// arguments evaluate when the statement runs; a closure around the call moves
// that evaluation to the switch's own call instead.
func isGoDeferCall(file *ast.File, node ast.Node) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GoStmt:
			if n.Call == node {
				found = true
			}
		case *ast.DeferStmt:
			if n.Call == node {
				found = true
			}
		}
		return true
	})
	return found
}

// contains is true when inner lies within outer by position, so a changed
// sub-expression of a constant value or array length is caught, not only the
// whole value.
func contains(outer, inner ast.Node) bool {
	return inner.Pos() >= outer.Pos() && inner.End() <= outer.End()
}
