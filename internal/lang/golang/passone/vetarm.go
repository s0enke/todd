package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// oneBuildVetted is oneBuildOut with a failed one build's vet findings
// (#1272): vet gives the lines of each switched file it rejects, and a
// mutant whose arm holds one falls back to its own build, as "vet finding";
// the one build runs again without it.
func oneBuildVetted(root, pkg string, plan []mutant, build func(overlay, out string) string, vet func(overlay string) map[string][]int) (map[int]fallbackKind, string) {
	return oneBuildVettedTyped(root, pkg, plan, build, vet, typeInfo)
}

// oneBuildVettedTyped is oneBuildVetted with typeOf in place of typeInfo.
func oneBuildVettedTyped(root, pkg string, plan []mutant, build func(overlay, out string) string, vet func(overlay string) map[string][]int, typeOf func(root, pkg string) (*typed, error)) (map[int]fallbackKind, string) {
	fell, out := oneBuildOutTyped(root, pkg, plan, build, typeOf)
	if out == "" {
		return fell, out
	}
	vetted := map[int]bool{}
	for file, lines := range vet(filepath.Join(".todd-passone", "sw_overlay.json")) {
		src, _ := os.ReadFile(file)
		for _, line := range lines {
			if n, ok := armAt(src, line); ok {
				vetted[n] = true
			}
		}
	}
	if len(vetted) == 0 {
		return fell, out
	}
	var rest []mutant
	for _, m := range plan {
		if !vetted[m.N] {
			rest = append(rest, m)
		}
	}
	fell, out = oneBuildOutTyped(root, pkg, rest, build, typeOf)
	for n := range vetted {
		fell[n] = "vet finding"
	}
	return fell, out
}

// vetFinding is a vet finding's line and the analyzer that reported it.
type vetFinding struct {
	line     int
	analyzer string
}

// uncovered is goflags without -cover (#1312): todd's units run adds it,
// and the one build fails under it, so vet never sees the views.
func uncovered(goflags string) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(goflags), func(flag string) bool { return flag == "-cover" }), " ")
}

// vetFindings runs go vet over pkg with overlay (#1272) and gives, for each
// switched file it rejects, its findings: the line from the posn fields of
// vet's JSON, file:line:col, after the "# pkg" lines vet writes before each
// package, and the analyzer, the key vet's JSON gives it under its package
// (#1276). vet may replay a cached run's output, whose posn names that
// run's folder, so a file is the overlay's folder joined with posn's base
// name.
func vetFindings(pkg, overlay string) map[string][]vetFinding {
	b, _ := exec.Command("go", "vet", "-json", "-overlay="+overlay, "./"+pkg).CombinedOutput()
	var body strings.Builder
	for _, l := range strings.SplitAfter(string(b), "\n") {
		if !strings.HasPrefix(l, "#") {
			body.WriteString(l)
		}
	}
	found := map[string][]vetFinding{}
	dec := json.NewDecoder(strings.NewReader(body.String()))
	for {
		var pkgs map[string]map[string]json.RawMessage
		if dec.Decode(&pkgs) != nil {
			return found
		}
		for _, analyzers := range pkgs {
			for analyzer, raw := range analyzers {
				var diags []struct{ Posn string }
				_ = json.Unmarshal(raw, &diags) // an analyzer's {"error": …} has no findings
				for _, d := range diags {
					posn, rest, _ := strings.Cut(d.Posn, ":")
					line, _, _ := strings.Cut(rest, ":")
					if filepath.Base(filepath.Dir(posn)) == filepath.Base(filepath.Dir(overlay)) { // only a switched file holds an arm
						n, _ := strconv.Atoi(line)
						file := filepath.Join(filepath.Dir(overlay), filepath.Base(posn))
						found[file] = append(found[file], vetFinding{n, analyzer})
					}
				}
			}
		}
	}
}

// countedVet is vet's lines, with each run's findings counted by analyzer
// into by (#1276).
func countedVet(vet func(overlay string) map[string][]vetFinding, by map[string]int) func(overlay string) map[string][]int {
	return func(overlay string) map[string][]int {
		lines := map[string][]int{}
		for file, found := range vet(overlay) {
			for _, f := range found {
				lines[file] = append(lines[file], f.line)
				by[f.analyzer]++
			}
		}
		return lines
	}
}

// timedVet is vet that adds each run's wall time to ms (#1276).
func timedVet(vet func(overlay string) map[string][]int, ms *int64) func(overlay string) map[string][]int {
	return func(overlay string) map[string][]int {
		start := time.Now()
		defer func() { *ms += time.Since(start).Milliseconds() }()
		return vet(overlay)
	}
}

// oneBuildViewed is oneBuildVetted with the vet views of a one build that
// compiled (#1276), and how many views it vetted: view i of every switched
// file goes into one overlay, vet runs once on it, and the mutants its
// findings fall back go to their own build as "vet finding".
func oneBuildViewed(root, pkg string, plan []mutant, build func(overlay, out string) string, vet func(overlay string) map[string][]int) (map[int]fallbackKind, string, int) {
	return oneBuildViewedTyped(root, pkg, plan, build, vet, typeInfo)
}

// oneBuildViewedTyped is oneBuildViewed with typeOf in place of typeInfo.
func oneBuildViewedTyped(root, pkg string, plan []mutant, build func(overlay, out string) string, vet func(overlay string) map[string][]int, typeOf func(root, pkg string) (*typed, error)) (map[int]fallbackKind, string, int) {
	// The builds and the views type each package once (roborev 686).
	typedBy := map[string]struct {
		ti  *typed
		err error
	}{}
	typeEach := typeOf
	typeOf = func(root, dir string) (*typed, error) {
		r, seen := typedBy[dir]
		if !seen {
			r.ti, r.err = typeEach(root, dir)
			typedBy[dir] = r
		}
		return r.ti, r.err
	}
	fell, out := oneBuildVettedTyped(root, pkg, plan, build, vet, typeOf)
	if out != "" { // every mutant builds on its own anyway
		return fell, out, 0
	}
	byFile := map[string][]mutantOverlay{}
	for _, m := range plan {
		var ov struct{ Replace map[string]string }
		_ = load(filepath.Join(".todd-passone", "overlays", strconv.Itoa(m.N)+".json"), &ov)
		for file, path := range ov.Replace {
			src, _ := os.ReadFile(path)
			byFile[file] = append(byFile[file], mutantOverlay{m.N, src})
		}
	}
	views := map[string][]view{}
	var k int
	for file, muts := range byFile {
		orig, _ := os.ReadFile(file)
		// The typer oneBuildFell switched the file's expression sites with
		// (#1105), so the same sites get a view.
		var typer exprTyper
		if ti, err := typeOf(root, filepath.Dir(file)); err == nil {
			typer = func(s, e int) (string, string) { return ti.typeAt(filepath.Base(file), s, e) }
		}
		views[file] = viewsOf(orig, muts, typer)
		k = max(k, len(views[file]))
	}
	for i := range k {
		replace := map[string]string{}
		in := map[string]view{} // by the path vet names it by
		for file, vs := range views {
			if i < len(vs) { // a file with fewer views sits this one out
				replace[file] = filepath.Join(".todd-passone", "vw"+strconv.Itoa(i)+"_"+strings.ReplaceAll(file, "/", "_"))
				writeFile(replace[file], []byte(vs[i].src))
				in[replace[file]] = vs[i]
			}
		}
		ovPath := filepath.Join(".todd-passone", "vw"+strconv.Itoa(i)+"_overlay.json")
		b, _ := json.Marshal(struct{ Replace map[string]string }{replace})
		writeFile(ovPath, b)
		found := vet(ovPath)
		for path, v := range in {
			for n := range viewFell(v, found[path]) {
				fell[n] = "vet finding"
			}
		}
	}
	return fell, out, k
}

// view is a mutated file with some of its closure-switched mutants in
// place and no closures (#1276), and the first and last line of each
// mutant's text in it.
type view struct {
	src  string
	arms map[int][2]int
}

// viewsOf is the vet views of orig (#1276): the one build hides an
// expression site's mutant in a closure, where go test's vet misses what
// the mutant's own build reports, so each view puts the mutant itself in
// place. View i holds the i-th mutant of each site; a statement site is
// left out, as its if/else shows vet the mutant already.
func viewsOf(orig []byte, mutants []mutantOverlay, typer exprTyper) []view {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", orig, 0)
	var sites []*site
	for _, m := range mutants {
		if s, reason := siteOf(m.n, orig, m.overlay, file, fset, typer); reason == "" {
			sites = append(sites, s)
		}
	}
	kept, _ := keep(sites)
	var placed [][]*site
	var walk func(groups []*group, off int)
	walk = func(groups []*group, off int) {
		for _, g := range groups {
			for i, s := range g.sites {
				for len(placed) <= off+i {
					placed = append(placed, nil)
				}
				placed[off+i] = append(placed[off+i], s)
			}
			walk(g.children, off+len(g.sites)) // a site inside g's place goes into views after g's
		}
	}
	walk(nest(groupsOf(slices.DeleteFunc(kept, func(s *site) bool { return s.kind != "expr" }))), 0)
	var views []view
	for _, in := range placed {
		var out strings.Builder
		arms := map[int][2]int{}
		pos := 0
		for _, s := range in {
			out.Write(orig[pos:s.start])
			first := strings.Count(out.String(), "\n") + 1
			out.WriteString(s.mutated)
			arms[s.n] = [2]int{first, strings.Count(out.String(), "\n") + 1}
			pos = s.end
		}
		out.Write(orig[pos:])
		views = append(views, view{out.String(), arms})
	}
	return views
}

// viewFell is the mutants of v that vet's findings at lines fall back to
// their own build (#1276): the mutant whose arm holds a line, and every
// mutant of v for a line in no arm, as two mutants in place together can
// give a finding neither gives alone.
func viewFell(v view, lines []int) map[int]bool {
	fell := map[int]bool{}
	for _, l := range lines {
		hit := false
		for n, arm := range v.arms {
			if arm[0] <= l && l <= arm[1] {
				fell[n], hit = true, true
			}
		}
		if !hit {
			for n := range v.arms {
				fell[n] = true
			}
		}
	}
	return fell
}

// armAt is the mutant whose arm of the switched file src holds line
// (#1272), and false when no arm does: mutantAt's, for the line's start, as
// render sets each arm on lines of its own.
func armAt(src []byte, line int) (int, bool) {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", src, 0) // render's output
	return mutantAt(file, &ast.Ident{NamePos: fset.File(file.Pos()).LineStart(line)})
}
