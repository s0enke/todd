package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// treeOf is the copy of the tree root (#1740); its test binary lies beside it.
func treeOf(root string) string { return filepath.Join(root, ".todd-passone", "tree") }

// copyTree copies root, the shadow, to dst under root's .todd-passone, which
// it leaves out (#1740): the regular files with their modes and the links as
// links. A vendor folder is copied as any other: Go's is part of the project.
// What it cannot read or write is missing or empty in the copy, where the
// tests' run with no mutant shows it.
func copyTree(root, dst string) {
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, _ error) error {
		rel, _ := filepath.Rel(root, path)
		target := filepath.Join(dst, rel)
		switch {
		case rel == ".todd-passone":
			return filepath.SkipDir
		case d.IsDir():
			_ = os.MkdirAll(target, os.ModePerm)
		case d.Type()&fs.ModeSymlink != 0:
			link, _ := os.Readlink(path)
			_ = os.Symlink(link, target)
		case d.Type().IsRegular():
			info, _ := d.Info()
			b, _ := os.ReadFile(path)
			_ = os.WriteFile(target, b, info.Mode().Perm())
		}
		return nil
	})
}

// switchTree puts the one build's switched sources on the disk of tree, the
// copy of root (#1740), each in place of its file: a link there would lead
// out of the copy. A folder that leads out of it is the problem: nothing is
// written there. The variable's file stays out, as each source has its own.
func switchTree(root, tree string) (problem string) {
	var ov struct{ Replace map[string]string }
	_ = load(filepath.Join(root, ".todd-passone", "sw_overlay.json"), &ov) // the one build read it
	inside, _ := filepath.EvalSymlinks(tree)
	for file, switched := range ov.Replace {
		if name := filepath.Base(file); name != "toddmutant.go" {
			target := filepath.Join(tree, file)
			dir, _ := filepath.EvalSymlinks(filepath.Dir(target))
			if rel, _ := filepath.Rel(inside, dir); !filepath.IsLocal(rel) {
				return "todd: " + file + " lies outside the copy of the tree"
			}
			src, _ := os.ReadFile(filepath.Join(root, switched))
			_ = os.Remove(target)
			writeFile(target, []byte(ownVar(src, fmt.Sprintf("toddMutant%x", name))))
		}
	}
	return ""
}

// treeRun is the -run pattern that takes every child test of plan, each
// mutant's patterns one time, and the limit of that run: four times the sum
// of the limits of the mutants that add a pattern, as the tests run one after
// the other and their own builds find a cold cache there.
func treeRun(plan []mutant) (pattern string, limit time.Duration) {
	var patterns []string
	for _, m := range plan {
		had := len(patterns)
		for _, p := range m.ChildRuns {
			if !slices.Contains(patterns, p) {
				patterns = append(patterns, p)
			}
		}
		if len(patterns) > had {
			limit += 4 * time.Duration(m.LimitMs) * time.Millisecond
		}
	}
	return strings.Join(patterns, "|"), limit
}

// childTree makes the copy of the tree for the child tests of plan (#1740):
// the shadow's files with the switched sources, one build of pkg's test
// binary there to bin, which logs what log says, and one run of the tests with
// no mutant. problem says why the copy is of no use, empty: it is. times are
// the ms of its steps.
func childTree(log readLog, root, tree, bin, pkg string, plan []mutant) (problem string, times map[string]any) {
	times = map[string]any{}
	start := time.Now()
	took := func(step string) {
		times[step] = time.Since(start).Milliseconds()
		start = time.Now()
	}
	copyTree(root, tree)
	problem = switchTree(root, tree)
	took("copyMs")
	if problem != "" {
		return problem, times
	}
	problem, _ = log.build(tree, pkg, "", bin)
	took("buildMs")
	if problem != "" {
		return problem, times
	}
	pattern, limit := treeRun(plan)
	v := verdict(runBin(filepath.Join(tree, pkg), limit, nil, bin, testArgs(pattern)...))
	took("testMs")
	if v != "escaped" {
		problem = "todd: the tests " + pattern + " of " + pkg + " fail in the copy of the tree with no mutant: " + v
	}
	return problem, times
}

// ownVar is the switched source src with a variable of its own, v, in place
// of the package's toddMutant (#1740): a test that copies named files of the
// package and builds them has no added file, so the switched file declares
// what it reads. The imports go on the package clause's line, under names of
// their own, so no line moves and the file's own imports stay.
func ownVar(src []byte, v string) string {
	fset := token.NewFileSet()
	f, _ := parser.ParseFile(fset, "x.go", src, 0) // the one build compiled it
	off := func(p token.Pos) int { return fset.Position(p).Offset }
	var out strings.Builder
	at := off(f.Name.End())
	out.Write(src[:at])
	out.WriteString(`; import (toddos "os"; toddstrconv "strconv")`)
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && isToddMutant(id) {
			out.Write(src[at:off(id.Pos())])
			out.WriteString(v)
			at = off(id.End())
		}
		return true
	})
	out.Write(src[at:])
	fmt.Fprintf(&out, "\nvar %s, _ = toddstrconv.Atoi(toddos.Getenv(\"TODD_MUTANT\"))\n", v)
	return out.String()
}
