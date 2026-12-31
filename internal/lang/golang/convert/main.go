// Command convert is Go's conversion answer (Q115, #1443): for each asked
// line of the module that is part of a type declaration, the lines where a
// value whose type contains that type becomes an interface, from SSA's
// MakeInterface. That is how fmt, encoding/json and reflect reach a field
// no line names.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

type line struct {
	File string
	Line int
}

// todd embeds it with its own go.mod and go.sum in .todd-convert of a
// shadow copy's module root, and runs it there, the asked lines on stdin:
//
//	go run -C .todd-convert .
//
// It prints nothing when it has no answer. Asked lines that do not decode
// end it with exit code 1 and the problem on stderr.
func main() {
	b, _ := io.ReadAll(os.Stdin) // an input that is cut short does not decode
	var asked []line
	if err := json.Unmarshal(b, &asked); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "convert: the asked lines on stdin:", err)
		os.Exit(1)
	}
	if out, err := answer(asked); err == nil {
		_, _ = os.Stdout.Write(out) // a failed write leaves no answer, as no output does
	}
}

// answer answers the asked lines for the module in the parent dir, as JSON.
func answer(asked []line) ([]byte, error) {
	root, _ := filepath.Abs("..")
	found, err := conversions(root, asked)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(found)
	return append(out, '\n'), err
}

// conversions are the lines of the module at root, its tests included,
// where a value whose type contains a type declared on an asked line
// becomes an interface: an explicit conversion's own line, else the line of
// the instruction that uses the value.
func conversions(root string, asked []line) ([]line, error) {
	env := append(os.Environ(), "GOFLAGS="+uncovered(os.Getenv("GOFLAGS")))
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadSyntax, Dir: root, Tests: true, Env: env}, "./...")
	if err != nil {
		return nil, err
	}
	if packages.PrintErrors(pkgs) > 0 {
		return nil, errors.New("the module does not type-check")
	}
	prog, _ := ssautil.Packages(pkgs, ssa.InstantiateGenerics)
	prog.Build()
	names := declared(pkgs, root, asked)
	var found []line
	for fn := range ssautil.AllFunctions(prog) {
		for _, b := range fn.Blocks {
			for _, ins := range b.Instrs {
				mi, ok := ins.(*ssa.MakeInterface)
				if !ok || !contains(mi.X.Type(), names, map[types.Type]bool{}) {
					continue
				}
				if fn.Syntax() == nil {
					return nil, errors.New("a conversion outside a function body")
				}
				pos := mi.Pos()
				if !pos.IsValid() {
					pos = (*mi.Referrers())[0].Pos()
				}
				p := prog.Fset.Position(pos)
				found = append(found, line{strings.TrimPrefix(p.Filename, root+string(filepath.Separator)), p.Line})
			}
		}
	}
	slices.SortFunc(found, func(a, b line) int { return cmp.Or(strings.Compare(a.File, b.File), a.Line-b.Line) })
	return slices.Compact(found), nil
}

// uncovered is goflags without -cover (#1634, as #1312 in passone): todd's
// coverage map run adds it, and under it go fails to build a test main
// that the load asks for.
func uncovered(goflags string) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(goflags), func(flag string) bool { return flag == "-cover" }), " ")
}

// declared are the named types declared on the asked lines.
func declared(pkgs []*packages.Package, root string, asked []line) map[*types.TypeName]bool {
	names := map[*types.TypeName]bool{}
	for _, p := range pkgs {
		for _, f := range p.Syntax {
			ast.Inspect(f, func(n ast.Node) bool {
				if s, ok := n.(*ast.TypeSpec); ok && spans(p, root, s, asked) {
					names[p.TypesInfo.Defs[s.Name].(*types.TypeName)] = true
				}
				return true
			})
		}
	}
	return names
}

// spans reports whether the type spec s covers an asked line.
func spans(p *packages.Package, root string, s *ast.TypeSpec, asked []line) bool {
	from, to := p.Fset.Position(s.Pos()), p.Fset.Position(s.End())
	file := strings.TrimPrefix(from.Filename, root+string(filepath.Separator))
	return slices.ContainsFunc(asked, func(l line) bool {
		return l.File == file && from.Line <= l.Line && l.Line <= to.Line
	})
}

// contains reports whether a value of type t holds a value of a named type
// in names: as itself, behind a pointer, in a container or in a field.
func contains(t types.Type, names map[*types.TypeName]bool, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		return names[t.Obj()] || contains(t.Underlying(), names, seen)
	case *types.Struct:
		for i := range t.NumFields() {
			if contains(t.Field(i).Type(), names, seen) {
				return true
			}
		}
	case *types.Map:
		return contains(t.Key(), names, seen) || contains(t.Elem(), names, seen)
	case interface{ Elem() types.Type }:
		return contains(t.Elem(), names, seen)
	}
	return false
}
