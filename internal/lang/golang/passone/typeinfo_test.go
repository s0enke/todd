package main

import (
	"go/ast"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeInfo type-checks a package from the export data of its dependencies (#1105,
// the gc importer, not the source importer) and records the type of every
// expression. Over a package that multiplies a duration, the product expression
// is typed time.Duration, which needs the imported package's export data, so the
// importer path is exercised.
func TestTypeInfo(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go": "package calc\n\nimport \"time\"\n\nfunc Dur(n int) time.Duration {\n\treturn time.Duration(n) * time.Second\n}\n",
	})

	ti, err := typeInfo(root, "calc")
	if err != nil {
		t.Fatal(err)
	}

	var product ast.Expr
	for _, f := range ti.files {
		ast.Inspect(f, func(n ast.Node) bool {
			if b, ok := n.(*ast.BinaryExpr); ok {
				product = b
			}
			return true
		})
	}
	if product == nil {
		t.Fatal("no binary expression parsed")
	}
	tv, ok := ti.info.Types[product]
	if !ok {
		t.Fatalf("the product expression has no recorded type")
	}
	if got := tv.Type.String(); got != "time.Duration" {
		t.Errorf("product typed %q; want time.Duration", got)
	}
}

// typeInfo reports go list's failure (#1105): a package that is not there has no
// export data, so there is nothing to type-check.
func TestTypeInfoListFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/x\n\ngo 1.25\n"})

	if _, err := typeInfo(root, "nope"); err == nil {
		t.Error("typeInfo on a package that is not there should error")
	}
}
