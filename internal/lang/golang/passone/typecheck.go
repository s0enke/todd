package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

// mutantAt is the mutant number of the switch branch that holds node, and
// whether one does (#1119). The planner renders each mutant as
// `if toddMutant == N { … }` or a `case N:` of a `switch toddMutant`, so a type
// error inside a branch maps to that mutant by its node; a node in no branch
// (the original) belongs to the whole-package fallback. The innermost holder
// wins, since a switch can nest in another's original branch.
func mutantAt(file *ast.File, node ast.Node) (int, bool) {
	var n int
	found := false
	ast.Inspect(file, func(outer ast.Node) bool {
		switch outer := outer.(type) {
		case *ast.IfStmt:
			if lit := toddMutantLit(outer.Cond); lit != nil && contains(outer.Body, node) {
				n, found = num(lit), true
			}
		case *ast.SwitchStmt:
			if isToddMutant(outer.Tag) {
				for _, c := range outer.Body.List {
					cc := c.(*ast.CaseClause)
					if contains(cc, node) {
						n, found = num(cc.List[0].(*ast.BasicLit)), true
					}
				}
			}
		}
		return true
	})
	return n, found
}

// typeCheckPrune switches byFile's mutants into originals, type-checks the
// package, and takes out the mutant whose branch holds the first error, then
// re-switches and re-checks until the package is clean or an error falls
// outside every branch (#1119). It returns the numbers of the mutants it took
// out, which the one build detects without compiling, and whether an error
// outside every branch leaves the whole package to the fallback. One error is
// taken per round on purpose: an error in one branch can cascade into another,
// so the rounds equal the broken mutants rather than a false kill.
func typeCheckPrune(pl *pkgList, pkgName string, originals map[string][]byte, byFile map[string][]mutantOverlay) ([]int, bool) {
	toddVar := "package " + pkgName + "\n\nvar toddMutant int\n"
	var removed []int
	for {
		sources := map[string]string{"toddmutant.go": toddVar}
		for f, ms := range byFile {
			var kept []mutantOverlay
			for _, m := range ms {
				if !slices.Contains(removed, m.n) {
					kept = append(kept, m)
				}
			}
			src, _ := switchFile(originals[f], kept)
			sources[f] = src
		}
		file, node, bad := checkSwitched(pl, sources)
		if !bad {
			return removed, false
		}
		n, ok := mutantAt(file, node)
		if !ok {
			return removed, true
		}
		removed = append(removed, n)
	}
}

// checkSwitched type-checks the switched package pl with the file sources in
// `sources` overriding or adding to its production files, and returns the file
// and innermost node at the FIRST type error, or ok=false when the package
// type-checks (#1119). Only the first error is reported on purpose: an error in
// one mutant's branch can cascade into follow-on errors inside another's, so
// the caller takes out the first error's mutant, re-renders and re-checks,
// which makes the rounds equal the broken mutants rather than a false kill.
func checkSwitched(pl *pkgList, sources map[string]string) (*ast.File, ast.Node, bool) {
	fset := token.NewFileSet()
	byPath := map[string]*ast.File{}
	var list []*ast.File
	add := func(name, src string) {
		path := filepath.Join(pl.dir, name)
		f, _ := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		byPath[path] = f
		list = append(list, f)
	}
	for _, name := range pl.goFiles {
		src, ok := sources[name]
		if !ok {
			b, _ := os.ReadFile(filepath.Join(pl.dir, name))
			src = string(b)
		}
		add(name, src)
	}
	for name, src := range sources {
		if !slices.Contains(pl.goFiles, name) {
			add(name, src)
		}
	}
	var pos token.Pos
	have := false
	conf := types.Config{Importer: exportImporter(fset, pl.exports), Error: func(e error) {
		if !have {
			pos, have = e.(types.Error).Pos, true
		}
	}}
	_, _ = conf.Check(pl.importPath, fset, list, nil)
	if !have {
		return nil, nil, false
	}
	p := fset.Position(pos)
	file := byPath[p.Filename]
	return file, innermost(file, p.Offset, p.Offset, fset), true
}

// isToddMutant is true when e is the toddMutant variable the planner switches on.
func isToddMutant(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "toddMutant"
}

// toddMutantLit is the integer literal N of a `toddMutant == N` condition, or
// nil when e is an original condition in the switched source.
func toddMutantLit(e ast.Expr) *ast.BasicLit {
	be, ok := e.(*ast.BinaryExpr)
	if !ok || !isToddMutant(be.X) {
		return nil
	}
	return be.Y.(*ast.BasicLit)
}

// num is the value of an integer literal the planner wrote into a switch.
func num(lit *ast.BasicLit) int {
	n, _ := strconv.Atoi(lit.Value)
	return n
}
