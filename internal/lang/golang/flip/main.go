// Command flip is the interface-flip analysis (#1054): for each old test type
// the edit gives a method, it decides whether a method now makes the type
// satisfy an interface it did not before (flip), gains it no interface
// (noflip), or can't be told (unknown, the fail-safe). It ships into the
// shadow like the other embedded programs and runs through TODD_EXEC.
//
// By cf's rule a dynamic call reaches a method only through an interface that
// names it, so a type flips iff one of its added method names appears in an
// interface literal of any package the test binary builds. The names come
// from parsed source, not export data, so an anonymous interface counts
// (errors.Is's interface{ Unwrap() error }, As's interface{ As(any) bool }),
// which export data would drop. A type is unknown when any package the test
// binary builds, other than reflect's own packages (#1074), reaches a method
// without naming it: a reflect method call by name or index, or a template
// package. A toolchain failure is unknown too.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type input struct {
	Dir     string              // the edited package's dir, relative to the module root
	Methods map[string][]string // old type -> the method names the edit adds to it
}

// todd gives the input as JSON on stdin. Without one that decodes, main prints
// nothing on stdout, says why on stderr and exits with a code that is not 0
// (Q148).
func main() {
	b, _ := io.ReadAll(os.Stdin) // an input that is cut short does not decode
	var in input
	if err := json.Unmarshal(b, &in); err != nil {
		fmt.Fprintln(os.Stderr, "flip: the input on stdin:", err)
		os.Exit(1)
	}
	_ = json.NewEncoder(os.Stdout).Encode(flips(in))
}

func flips(in input) map[string]string {
	out := map[string]string{}
	pkgs, err := list(in.Dir)
	if err != nil {
		for t := range in.Methods {
			out[t] = "unknown"
		}
		return out
	}
	names := interfaceNames(pkgs)
	dyn := anyDynamic(pkgs)
	for t, methods := range in.Methods {
		switch {
		case dyn:
			out[t] = "unknown"
		case anyNamed(methods, names):
			out[t] = "flip"
		default:
			out[t] = "noflip"
		}
	}
	return out
}

type listed struct {
	ImportPath   string
	Dir          string
	GoFiles      []string
	CgoFiles     []string
	TestGoFiles  []string
	XTestGoFiles []string
}

// list is every package the test binary of dir builds, the standard library
// included (go list -deps -test), with its dir and files. Without -e a
// toolchain problem exits non-zero, so the caller falls back to unknown.
func list(dir string) ([]listed, error) {
	out, err := exec.Command("go", "list", "-json", "-deps", "-test", "./"+dir).Output()
	if err != nil {
		return nil, err
	}
	return parseList(out)
}

func parseList(out []byte) ([]listed, error) {
	var pkgs []listed
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p listed
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

// interfaceNames is every method name declared by an interface literal in the
// non-test source (GoFiles, CgoFiles) of any listed package.
func interfaceNames(pkgs []listed) map[string]bool {
	names := map[string]bool{}
	for _, p := range pkgs {
		var files []string
		files = append(files, p.GoFiles...)
		files = append(files, p.CgoFiles...)
		for _, f := range files {
			for _, m := range interfaceMethods(parse(filepath.Join(p.Dir, f))) {
				names[m] = true
			}
		}
	}
	return names
}

// reflectPkgs are the packages that define reflect's method calls (Method,
// MethodByName); their own source calls them, so a scan excludes them and
// counts only callers, or the fold would die in every binary (#1074).
var reflectPkgs = map[string]bool{"reflect": true, "internal/reflectlite": true, "internal/abi": true}

// anyDynamic reports whether any package the test binary builds, other than
// reflect's own packages, reaches a method without naming it: a reflect method
// call or a template package (#1074). It scans each package's GoFiles; a test
// variant's GoFiles hold the test files, so the edited package's test code is
// scanned too. testify's suite.Run walks reflect.Type.Method(i) in testify, so
// a dependency counts, not only the edited package.
func anyDynamic(pkgs []listed) bool {
	for _, p := range pkgs {
		if reflectPkgs[p.ImportPath] {
			continue
		}
		for _, f := range p.GoFiles {
			if dynamic(parse(filepath.Join(p.Dir, f))) {
				return true
			}
		}
	}
	return false
}

// parse reads path and parses it; string(src) is "" for a missing file (go
// list's virtual _testmain.go), which ParseFile takes as empty source, so it
// never reads the absent file and never returns nil.
func parse(path string) *ast.File {
	src, _ := os.ReadFile(path)
	f, _ := parser.ParseFile(token.NewFileSet(), path, string(src), 0)
	return f
}

// interfaceMethods names the methods an interface literal declares; an
// embedded interface or a constraint type element has no name of its own.
func interfaceMethods(file *ast.File) []string {
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		if it, ok := n.(*ast.InterfaceType); ok {
			for _, m := range it.Methods.List {
				for _, id := range m.Names {
					out = append(out, id.Name)
				}
			}
		}
		return true
	})
	return out
}

// dynamic reports whether a file reaches a method without naming it: a call of
// a reflect method (Method or MethodByName, on a reflect.Type or reflect.Value,
// testify's suite.Run walks Method(i) in a dependency), or a template package
// that calls methods named in the template text (#1054, #1074). It matches a
// call, not any selector, so the abi.Method type reference in runtime is not
// taken for one. NumMethod only counts and reaches none, so it is not a hit: on
// Go 1.26.10 encoding/json calls it and every test binary links json, which
// would kill the fold. A call of a user method named Method counts, a
// fail-closed false hit (go/types trips it). The callers exclude reflect's own
// packages, where these calls are the definitions.
func dynamic(file *ast.File) bool {
	var tmpl, method bool
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
				switch sel.Sel.Name {
				case "Method", "MethodByName":
					method = true
				}
			}
		case *ast.ImportSpec:
			switch strings.Trim(n.Path.Value, `"`) {
			case "text/template", "html/template":
				tmpl = true
			}
		}
		return true
	})
	return tmpl || method
}

func anyNamed(methods []string, names map[string]bool) bool {
	for _, m := range methods {
		if names[m] {
			return true
		}
	}
	return false
}
