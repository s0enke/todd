//go:build census

// Package census tool (#1128): the planner census.
//
// It reads the real planner (switchFile, typed as the helper types it)
// over real mutago listings of todd's own packages and tallies the switched
// count and the fallback reasons, so the before/after acceptance for the
// planner work uses one tool both times.
//
// It lives in the passone package, not under research/, because it calls the
// unexported switchFile and mutantOverlay: the owning tool answers, no
// hand-copy of the planner's rules (repo rule). The //go:build census tag keeps
// it out of `go test ./...` where the tag is not set, and out of the
// self-guard's build; it compiles only under -tags census. The refactor service
// sets the tag (#1683), so a go test ./... there runs it. See
// research/passone-planner-census/README.md to run it.
package main

import (
	"bytes"
	"cmp"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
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
	shapes := map[string]int{}        // #1251: an overlapping site's shape, by the kept sites it overlaps
	examples := map[string][]string{} // #1251: the first few of each shape
	var total, switched, applyErr, readErr, same int
	type pc struct{ sw, fb, n int }
	perPkg := map[string]pc{}

	for _, pkg := range pkgs {
		listing, problem := mutation.List(git.Adapter{}, golang.Go{}, cfg, root, nil, pkg, nil)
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
			for i, m := range ms {
				out, err := judge.ApplyDiff(string(orig), m.Diff)
				if err != nil {
					applyErr++
					continue
				}
				ovs = append(ovs, mutantOverlay{n: i + 1, overlay: []byte(out)})
			}
			var typer exprTyper // #1105: the planner types non-boolean sites as the helper does
			if ti != nil {
				typer = func(s, e int) (string, string) { return ti.typeAt(filepath.Base(file), s, e) }
			}
			_, fbs := switchFile(orig, ovs, typer)
			total += len(ovs)
			pn += len(ovs)
			pfb += len(fbs)
			psw += len(ovs) - len(fbs)
			switched += len(ovs) - len(fbs)
			for _, fb := range fbs {
				reasons[string(fb.reason)]++
			}
			same += samePlace(orig, ovs, typer)
			for _, d := range overlapping(orig, ovs, typer) {
				shape := d.shape
				shapes[shape]++
				if len(examples[shape]) < 3 {
					examples[shape] = append(examples[shape], fmt.Sprintf("%s:%d %q", file, d.line, d.text))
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
	printDesc(reasons)
	fmt.Printf("groups sharing their place with another kind (#1251): %d\n", same)
	fmt.Println("\n-- overlapping site shapes (desc, #1251) --")
	printDesc(shapes)
	for _, shape := range slices.Sorted(maps.Keys(examples)) {
		fmt.Printf("\n%s:\n  %s\n", shape, strings.Join(examples[shape], "\n  "))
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

// overlap is a site the planner dropped as overlapping, with its shape, line
// and original text.
type overlap struct {
	shape string
	line  int
	text  string
}

// overlapping are the sites keep drops in a file, each shaped by the kept
// sites it overlaps: "<kind> around <kinds>" when it holds them all, or
// "<kind> partly over a kept site" (#1251). The sites and the drop come from
// the planner's own siteOf and keep.
func overlapping(orig []byte, ovs []mutantOverlay, typer exprTyper) []overlap {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", orig, 0)
	if err != nil {
		return nil
	}
	var sites []*site
	for _, o := range ovs {
		if s, reason := siteOf(o.n, orig, o.overlay, file, fset, typer); reason == "" {
			sites = append(sites, s)
		}
	}
	kept, dropped := keep(sites)
	var out []overlap
	for _, d := range dropped {
		var in []string
		partial := false
		for _, k := range kept {
			if k.end <= d.start || d.end <= k.start {
				continue
			}
			if d.start <= k.start && k.end <= d.end {
				in = append(in, k.kind)
			} else {
				partial = true
			}
		}
		slices.Sort(in)
		shape := d.kind + " around " + strings.Join(slices.Compact(in), "+")
		if partial {
			shape = d.kind + " partly over a kept site"
		}
		out = append(out, overlap{shape, bytes.Count(orig[:d.start], []byte("\n")) + 1, firstLine(string(orig[d.start:d.end]))})
	}
	return out
}

// samePlace counts the switched groups in a file that share their place with
// another group of a different kind, which nest orders by kind (#1251).
func samePlace(orig []byte, ovs []mutantOverlay, typer exprTyper) int {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", orig, 0)
	if err != nil {
		return 0
	}
	var sites []*site
	for _, o := range ovs {
		if s, reason := siteOf(o.n, orig, o.overlay, file, fset, typer); reason == "" {
			sites = append(sites, s)
		}
	}
	kept, _ := keep(sites)
	groups := groupsOf(kept)
	n := 0
	for i, g := range groups {
		if slices.ContainsFunc(groups, func(o *group) bool { return o != groups[i] && o.start == g.start && o.end == g.end }) {
			n++
		}
	}
	return n
}

func printDesc(m map[string]int) {
	type kv struct {
		k string
		v int
	}
	var rs []kv
	for k, v := range m {
		rs = append(rs, kv{k, v})
	}
	slices.SortFunc(rs, func(a, b kv) int { return cmp.Or(cmp.Compare(b.v, a.v), cmp.Compare(a.k, b.k)) })
	for _, r := range rs {
		fmt.Printf("%6d  %s\n", r.v, r.k)
	}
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
