package golang

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Tests maps the top-level Test functions of a _test.go file (except
// TestMain) to their source text, doc comment (directives) included.
func (Go) Tests(src []byte) (map[string]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	tests := map[string]string{}
	for _, d := range f.Decls {
		if isTest(d) {
			fn := d.(*ast.FuncDecl)
			start := fn.Pos()
			if fn.Doc != nil {
				start = fn.Doc.Pos()
			}
			tests[fn.Name.Name] = string(src[fset.Position(start).Offset:fset.Position(fn.End()).Offset])
		}
	}
	return tests, nil
}

func isTest(d ast.Decl) bool {
	fn, ok := d.(*ast.FuncDecl)
	return ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") && fn.Name.Name != "TestMain"
}

// NonTests prints everything in a _test.go file but its Test functions
// (package, imports, helpers, TestMain), one declaration after the other,
// then the comments outside the tests: they may be directives
// (//go:embed, //go:build).
func (Go) NonTests(src []byte) (string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("package " + f.Name.Name + "\n")
	var tests []*ast.FuncDecl
	for _, d := range f.Decls {
		if isTest(d) {
			tests = append(tests, d.(*ast.FuncDecl))
			continue
		}
		_ = printer.Fprint(&b, fset, d) // a parsed declaration always prints, and a strings.Builder never fails a write
		b.WriteString("\n")
	}
	for _, g := range f.Comments {
		inTest := false
		for _, fn := range tests {
			start := fn.Pos()
			if fn.Doc != nil {
				start = fn.Doc.Pos()
			}
			inTest = inTest || (start <= g.Pos() && g.Pos() < fn.End())
		}
		for _, c := range g.List {
			if !inTest {
				b.WriteString(c.Text + "\n")
			}
		}
	}
	return b.String(), nil
}

// Coverage runs the named tests of the package in dir with a coverprofile.
func (Go) Coverage(dir string, tests []string) (argv []string, profile string) {
	const out = ".todd-cover.out"
	return trimpath("go", "test", "-json", "-run", "^("+strings.Join(tests, "|")+")$", "-coverprofile="+out, "./"+filepath.ToSlash(dir)), out
}

// Covered reads a coverprofile (lines "file:l.c,l.c stmts count") and maps
// every block that ran to the function around it, from the package's
// sources under root.
func (Go) Covered(root, dir string, profile []byte) ([]string, error) {
	ran := map[string][]int{} // file -> the lines its blocks that ran start on
	sc := bufio.NewScanner(bytes.NewReader(profile))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "mode:") || line == "" {
			continue
		}
		colon := strings.LastIndex(line, ":")
		if colon < 0 {
			return nil, fmt.Errorf("coverprofile line %q", line)
		}
		fields := strings.Fields(line[colon+1:])
		if len(fields) != 3 {
			return nil, fmt.Errorf("coverprofile line %q", line)
		}
		if fields[2] == "0" {
			continue
		}
		start, _, _ := strings.Cut(fields[0], ".")
		n, err := strconv.Atoi(start)
		if err != nil {
			return nil, fmt.Errorf("coverprofile line %q: %w", line, err)
		}
		// The profile names files by import path; all are in this package.
		name := filepath.Base(line[:colon])
		ran[name] = append(ran[name], n)
	}
	fset := token.NewFileSet()
	names := map[string]bool{}
	for name, lines := range ran {
		f, err := parser.ParseFile(fset, filepath.Join(root, dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, d := range f.Decls {
			for _, n := range lines {
				if fn, ok := d.(*ast.FuncDecl); ok && fset.Position(fn.Pos()).Line <= n && n <= fset.Position(fn.End()).Line {
					names[fn.Name.Name] = true
				}
			}
		}
	}
	funcs := make([]string, 0, len(names))
	for name := range names {
		funcs = append(funcs, name)
	}
	sort.Strings(funcs)
	return funcs, nil
}
