package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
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

// typeCheck lists the package under root and prunes the plan's mutants whose
// switched branch does not compile (#1119), returning them by number so run
// leaves them out of the report without a build. Each mutant's overlay (its
// source with the diff applied) is read and grouped by the file it mutates,
// keyed by base name to match the package's listed files; typeCheckPrune
// switches them, type-checks the package and takes out the broken ones. It
// also takes out a mutant that only changes the comparison of an if with an
// empty body and no else, which no test can detect (#1294).
//
// The second result is the check's problem: empty when it ran, and the error
// when the package will not list, which removes none, so run logs it rather
// than removing none in silence (#1119).
//
// Each mutant is checked in its own package (Pkg), the tested package pkg when
// the plan names none (#1148).
func typeCheck(root, pkg string, plan []mutant) (map[int]bool, string) {
	byPkg := map[string][]mutant{}
	for _, m := range plan {
		p := m.Pkg
		if p == "" {
			p = pkg
		}
		byPkg[p] = append(byPkg[p], m)
	}
	out := map[int]bool{}
	var problem string
	for p, ms := range byPkg {
		removed, pr := typeCheckPkg(root, p, ms)
		for n := range removed {
			out[n] = true
		}
		if problem == "" {
			problem = pr
		}
	}
	return out, problem
}

// typeCheckPkg is typeCheck for mutants of the one package pkg.
func typeCheckPkg(root, pkg string, plan []mutant) (map[int]bool, string) {
	pl, err := listPkg(root, pkg)
	if err != nil {
		return nil, "todd: cannot type-check " + pkg + ": " + err.Error()
	}
	byFile := map[string][]mutantOverlay{}
	own := map[int]map[string]string{} // each mutant's files, as it alone builds them
	originals := map[string][]byte{}
	var pkgName string // the package clause: a directory is no package name
	for _, m := range plan {
		var ov struct{ Replace map[string]string }
		_ = load(filepath.Join(".todd-passone", "overlays", strconv.Itoa(m.N)+".json"), &ov)
		own[m.N] = map[string]string{}
		for file, path := range ov.Replace {
			base := filepath.Base(file)
			src, _ := os.ReadFile(path)
			byFile[base] = append(byFile[base], mutantOverlay{m.N, src})
			own[m.N][base] = string(src)
			if _, ok := originals[base]; !ok {
				orig, _ := os.ReadFile(file)
				originals[base] = orig
				pkgName = packageName(orig)
			}
		}
	}
	// A non-boolean expression site switches with its go/types type (#1105).
	ti := typedOf(pl)
	typers := map[string]exprTyper{}
	for f := range byFile {
		typers[f] = func(s, e int) (string, string) { return ti.typeAt(f, s, e) }
	}
	// A mutant that falls back is built on its own, which sees its errors.
	for f, ms := range byFile {
		_, fbs := switchFile(originals[f], ms, typers[f])
		for _, fb := range fbs {
			delete(own, fb.n)
		}
	}
	removed, _ := typeCheckPrune(pl, pkgName, originals, byFile, typers)
	removed = append(removed, brokenOwn(pl, own)...)
	out := map[int]bool{}
	for _, n := range removed {
		out[n] = true
	}
	for f, ms := range byFile {
		for _, m := range ms {
			if emptyIfCondition(originals[f], m.overlay) {
				out[m.n] = true // no test can detect it (#1294)
			}
		}
	}
	return out, ""
}

// typeCheckPrune switches byFile's mutants into originals, type-checks the
// package, and takes out the mutant whose branch holds the first error, then
// re-switches and re-checks until the package is clean or an error falls
// outside every branch (#1119). It returns the numbers of the mutants it took
// out, which run leaves out of the report without a build, and whether the whole
// package is left to the fallback. One error is taken per round on purpose: an
// error in one branch can cascade into another, so the rounds equal the broken
// mutants rather than a false kill.
//
// An error outside every branch is a missing return. An if or switch is
// terminating only when every branch is, and wrap renders the original in the
// else or default, so a dropped return is the only error that can fall outside
// a branch. The mutant to blame is the one that still breaks the package when
// it is the only one switched, so each still-kept mutant is re-checked alone.
// That needs a baseline go/types accepts: go/types reads the listed files and
// can disagree with the gc build (cgo), and then every mutant looks broken
// alone. So the unswitched package is checked first; if it is not clean, or no
// mutant breaks alone, the whole package goes to the fallback.
//
// Each file's non-boolean expression sites are switched by the typer typers
// holds for it (#1105); a file with none falls them back.
func typeCheckPrune(pl *pkgList, pkgName string, originals map[string][]byte, byFile map[string][]mutantOverlay, typers map[string]exprTyper) ([]int, bool) {
	toddVar := "package " + pkgName + "\n\nvar toddMutant int\n"
	sourcesWith := func(keep func(int) bool) map[string]string {
		sources := map[string]string{"toddmutant.go": toddVar}
		for f, ms := range byFile {
			var kept []mutantOverlay
			for _, m := range ms {
				if keep(m.n) {
					kept = append(kept, m)
				}
			}
			src, _ := switchFile(originals[f], kept, typers[f])
			sources[f] = src
		}
		return sources
	}
	var removed []int
	for {
		var keptNums []int
		for _, ms := range byFile {
			for _, m := range ms {
				if !slices.Contains(removed, m.n) {
					keptNums = append(keptNums, m.n)
				}
			}
		}
		file, node, bad := checkSwitched(pl, sourcesWith(func(n int) bool { return !slices.Contains(removed, n) }))
		if !bad {
			return removed, false
		}
		n, ok := mutantAt(file, node)
		if !ok {
			failedAlone := brokenAlone(pl, sourcesWith, keptNums)
			if failedAlone == nil {
				return removed, true
			}
			removed = append(removed, failedAlone...)
			continue
		}
		removed = append(removed, n)
	}
}

// brokenAlone re-checks each kept mutant on its own and returns the ones whose
// branch still breaks the package, so typeCheckPrune can take them out when the
// first error fell outside every branch (#1119). It returns nil when the
// unswitched baseline is not clean — go/types disagreeing with the gc build,
// e.g. cgo — since then no mutant can be blamed and the whole package goes to
// the fallback.
func brokenAlone(pl *pkgList, sourcesWith func(keep func(int) bool) map[string]string, keptNums []int) []int {
	_, _, baselineBad := checkSwitched(pl, sourcesWith(func(int) bool { return false }))
	var failedAlone []int
	if !baselineBad {
		for _, k := range keptNums {
			if _, _, bad := checkSwitched(pl, sourcesWith(func(x int) bool { return x == k })); bad {
				failedAlone = append(failedAlone, k)
			}
		}
	}
	return failedAlone
}

// brokenOwn type-checks each mutant in its own files, unswitched, and returns
// the ones that do not compile (#1188). The switched source hides an error
// that only the mutant's own file shows: a removal that leaves a variable or
// import unused still has the original branch using it. As in brokenAlone, a
// baseline go/types rejects (cgo) blames none.
func brokenOwn(pl *pkgList, own map[int]map[string]string) []int {
	if _, _, bad := checkSwitched(pl, nil); bad {
		return nil
	}
	var broken []int
	for n, sources := range own {
		if _, _, bad := checkSwitched(pl, sources); bad {
			broken = append(broken, n)
		}
	}
	return broken
}

// typeCheckOwn is the type check of a run that only checks (#2130): the
// mutants of plan that do not compile, each checked in its own files. No build
// follows that could see an error, so it covers each mutant, also one that the
// planner cannot switch. The second result says why it cannot tell.
func typeCheckOwn(root, pkg string, plan []mutant) (map[int]bool, string) {
	pl, err := listPkg(root, pkg)
	if err != nil {
		return nil, "todd: cannot type-check " + pkg + ": " + err.Error()
	}
	return brokenInOwnFiles(pl, pkg, plan)
}

// brokenInOwnFiles is typeCheckOwn for the listed package pl. It cannot tell
// when go/types rejects the package without a mutant (cgo), nor for a mutant
// with no overlay or in a file that go list does not name. As typeCheck, it
// also takes out a mutant that no test can detect (#1294).
func brokenInOwnFiles(pl *pkgList, pkg string, plan []mutant) (map[int]bool, string) {
	if _, _, bad := checkSwitched(pl, nil); bad {
		return nil, "todd: cannot type-check " + pkg + ": go/types rejects it without a mutant"
	}
	out := map[int]bool{}
	for _, m := range plan {
		var ov struct{ Replace map[string]string }
		_ = load(filepath.Join(".todd-passone", "overlays", strconv.Itoa(m.N)+".json"), &ov)
		if len(ov.Replace) == 0 {
			return nil, "todd: cannot type-check mutant " + m.ID + ": it has no overlay"
		}
		for file, path := range ov.Replace { // one file: a mutant changes no other
			base := filepath.Base(file)
			if !slices.Contains(pl.goFiles, base) {
				return nil, "todd: cannot type-check " + file + ": go list does not name it"
			}
			orig, _ := os.ReadFile(file)
			src, _ := os.ReadFile(path)
			_, _, bad := checkSwitched(pl, map[string]string{base: string(src)})
			if bad || emptyIfCondition(orig, src) {
				out[m.N] = true
			}
		}
	}
	return out, ""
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
	p := fset.PositionFor(pos, false) // a //line directive changes the name (#2130)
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

// pkgList is a package as `go list` describes it (#1105): its import path, its
// directory, its production Go files, and the compiled export file of every
// dependency for the gc importer.
type pkgList struct {
	importPath, dir string
	goFiles         []string
	exports         map[string]string
}

// listPkg runs `go list -deps -export` for pkg under root (#1105). go list
// honours the build tags in GOFLAGS and lists only the production files, so the
// files and types are the one build's (#1119). go list lists the named package
// last; it has validated the JSON and the files, so a decode there cannot fail.
func listPkg(root, pkg string) (*pkgList, error) {
	cmd := exec.Command("go", "list", "-deps", "-export", "-json=ImportPath,Export,Dir,GoFiles", "./"+pkg)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	pl := &pkgList{exports: map[string]string{}}
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p struct {
			ImportPath, Export, Dir string
			GoFiles                 []string
		}
		_ = dec.Decode(&p)
		if p.Export != "" {
			pl.exports[p.ImportPath] = p.Export
		}
		pl.importPath, pl.dir, pl.goFiles = p.ImportPath, p.Dir, p.GoFiles
	}
	return pl, nil
}

// exportImporter is the gc importer that reads each dependency's compiled export
// file from exports, the source importer being 0.7-2s per package (#1105).
func exportImporter(fset *token.FileSet, exports map[string]string) types.Importer {
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})
}
