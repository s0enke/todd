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
// which export data would drop. A type is unknown when the edited package's
// own test code reaches a method without naming it: reflection by method name,
// or a template package. A toolchain failure is unknown too.
package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type input struct {
	Dir     string              // the edited package's dir, relative to the module root
	Methods map[string][]string // old type -> the method names the edit adds to it
}

func main() {
	b, _ := os.ReadFile(".todd-flip/input.json") // todd wrote it
	var in input
	_ = json.Unmarshal(b, &in)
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
	cwd, _ := os.Getwd()
	dyn := editedDynamic(pkgs, filepath.Join(cwd, in.Dir))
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

// editedDynamic reports whether the edited package (the one at own), in its
// own test files, reaches a method without naming it.
func editedDynamic(pkgs []listed, own string) bool {
	for _, p := range pkgs {
		if p.Dir != own {
			continue
		}
		var files []string
		files = append(files, p.TestGoFiles...)
		files = append(files, p.XTestGoFiles...)
		for _, f := range files {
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

// dynamic reports whether a file reaches a method without naming it: a call by
// reflect method name (reflect.Value/Type.MethodByName), or a template package
// that calls methods named in the template text.
func dynamic(file *ast.File) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if n.Sel.Name == "MethodByName" {
				found = true
			}
		case *ast.ImportSpec:
			path := strings.Trim(n.Path.Value, `"`)
			if path == "text/template" || path == "html/template" {
				found = true
			}
		}
		return !found
	})
	return found
}

func anyNamed(methods []string, names map[string]bool) bool {
	for _, m := range methods {
		if names[m] {
			return true
		}
	}
	return false
}
