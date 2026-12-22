package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// copyTree copies root, the shadow, to dst under root's .todd-passone, which
// it leaves out (#1740): the files with their modes and the links as links. A
// vendor folder is copied as any other: Go's is part of the project. What it
// cannot read or write is missing in the copy, where the tests' run with no
// mutant shows it.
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
		default:
			info, _ := d.Info()
			b, _ := os.ReadFile(path)
			_ = os.WriteFile(target, b, info.Mode().Perm())
		}
		return nil
	})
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
