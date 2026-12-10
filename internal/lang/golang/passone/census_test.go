//go:build census

// Package census tool (#1128): the planner census.
//
// It reads the real planner (switchFile) over real mutago listings of todd's
// own packages and tallies the switched count and the fallback reasons, so the
// before/after acceptance for the planner work uses one tool both times.
//
// It lives in the passone package, not under research/, because it calls the
// unexported switchFile and mutantOverlay: the owning tool answers, no
// hand-copy of the planner's rules (repo rule). The //go:build census tag keeps
// it out of `go test ./...` and out of the self-guard's build; it compiles only
// under -tags census. See research/passone-planner-census/README.md to run it.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	runnerpkg "github.com/s0enke/todd/internal/runner"
)

func censusRoot(t *testing.T) string {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod found")
		}
		dir = parent
	}
}

// censusPkgs lists todd's product packages (dirs with a non-test .go file),
// skipping dot-dirs, testdata, vendor and the poc/ spike fixtures. Override with
// TODD_CENSUS_PKGS (comma-separated) to measure a subset.
func censusPkgs(t *testing.T, root string) []string {
	if env := os.Getenv("TODD_CENSUS_PKGS"); env != "" {
		return strings.Split(env, ",")
	}
	seen := map[string]bool{}
	var pkgs []string
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" || name == "poc") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		rel = filepath.ToSlash(rel)
		if !seen[rel] {
			seen[rel] = true
			pkgs = append(pkgs, rel)
		}
		return nil
	})
	sort.Strings(pkgs)
	return pkgs
}

func TestCensus(t *testing.T) {
	root := censusRoot(t)
	pkgs := censusPkgs(t, root)
	cfg := runnerpkg.ConfigFrom([]string{"GOFLAGS="})

	reasons := map[string]int{}
	typedReasons := map[string]int{}
	var total, switched, applyErr, readErr int
	type pc struct{ sw, fb, n int }
	perPkg := map[string]pc{}

	for _, pkg := range pkgs {
		listing, problem := mutation.List(golang.Go{}, cfg, root, nil, pkg, nil)
		if problem != "" {
			fmt.Printf("SKIP %-45s %s\n", pkg, firstLine(problem))
			continue
		}
		byFile := map[string][]lang.Mutant{}
		for _, m := range listing {
			byFile[m.File] = append(byFile[m.File], m)
		}
		var psw, pfb, pn int
		ti, _ := typeInfo(root, pkg) // #1105: what go/types says of each non-boolean expression site
		for file, ms := range byFile {
			orig, err := os.ReadFile(filepath.Join(root, file))
			if err != nil {
				readErr += len(ms)
				continue
			}
			var ovs []mutantOverlay
			overlays := map[int][]byte{}
			for i, m := range ms {
				out, err := judge.ApplyDiff(string(orig), m.Diff)
				if err != nil {
					applyErr++
					continue
				}
				ovs = append(ovs, mutantOverlay{n: i + 1, overlay: []byte(out)})
				overlays[i+1] = []byte(out)
			}
			var typer exprTyper // #1105: the planner types non-boolean sites as the helper does
			if ti != nil {
				typer = func(s, e int) (string, string) { return ti.typeAt(filepath.Base(file), s, e) }
			}
			_, fbs := switchFileTyped(orig, ovs, typer)
			total += len(ovs)
			pn += len(ovs)
			pfb += len(fbs)
			psw += len(ovs) - len(fbs)
			switched += len(ovs) - len(fbs)
			for _, fb := range fbs {
				reasons[string(fb.reason)]++
				if fb.reason == "non-boolean expression" {
					typedReasons[censusExprType(ti, filepath.Base(file), orig, overlays[fb.n])]++
				}
			}
		}
		perPkg[pkg] = pc{psw, pfb, pn}
	}

	fmt.Println("\n==== #1128 planner census over todd's packages ====")
	fmt.Printf("packages listed: %d\n", len(perPkg))
	fmt.Printf("mutants classified: %d\n", total)
	fmt.Printf("switched: %d (%.1f%%)\n", switched, pct(switched, total))
	fmt.Printf("fell back: %d (%.1f%%)\n", total-switched, pct(total-switched, total))
	if applyErr > 0 || readErr > 0 {
		fmt.Printf("excluded (diff did not apply / file unread): %d / %d\n", applyErr, readErr)
	}
	fmt.Println("\n-- fallback reasons (desc) --")
	type kv struct {
		k string
		v int
	}
	var rs []kv
	for k, v := range reasons {
		rs = append(rs, kv{k, v})
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].v > rs[j].v })
	for _, r := range rs {
		fmt.Printf("%6d  %s\n", r.v, r.k)
	}
	fmt.Println("\n-- non-boolean expression sites by exprType (#1105, desc) --")
	rs = nil
	for k, v := range typedReasons {
		rs = append(rs, kv{k, v})
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].v > rs[j].v })
	for _, r := range rs {
		fmt.Printf("%6d  %s\n", r.v, r.k)
	}
	fmt.Println("\n-- per package (switched/fallback/total) --")
	var names []string
	for k := range perPkg {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, n := range names {
		p := perPkg[n]
		fmt.Printf("%-48s %4d / %4d / %4d\n", n, p.sw, p.fb, p.n)
	}
}

// censusExprType is exprType's verdict for the site of the mutant whose overlay
// is mut (#1105): "switchable", or the reason it falls back. The site is the
// original node sitePath ends at, the one siteOf classifies; the same node is
// found in ti's parse of the file by its byte range, the deepest expression
// that spans exactly it.
func censusExprType(ti *typed, base string, orig, mut []byte) string {
	if ti == nil {
		return "no type info"
	}
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", orig, 0)
	fileMut, _ := parser.ParseFile(token.NewFileSet(), "x.go", mut, 0)
	path := sitePath(file, fileMut)
	a := path[len(path)-1].a
	lo, hi := fset.Position(a.Pos()).Offset, fset.Position(a.End()).Offset
	for _, tf := range ti.files {
		if filepath.Base(ti.fset.File(tf.Pos()).Name()) != base {
			continue
		}
		off := func(p token.Pos) int { return ti.fset.Position(p).Offset }
		var node ast.Expr
		var parent ast.Node
		var stack []ast.Node
		ast.Inspect(tf, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if e, ok := n.(ast.Expr); ok && off(n.Pos()) == lo && off(n.End()) == hi {
				node = e
				parent = nil
				if len(stack) > 0 {
					parent = stack[len(stack)-1]
				}
			}
			stack = append(stack, n)
			return true
		})
		if node == nil {
			return "no node at the site"
		}
		if _, reason := ti.exprType(tf, node, parent); reason != "" {
			return reason
		}
		return "switchable"
	}
	return "file not in type info"
}

func pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return 100 * float64(a) / float64(b)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
