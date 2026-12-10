package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// oneBuildVetted is oneBuildOut with a failed one build's vet findings
// (#1272): vet gives the lines of each switched file it rejects, and a
// mutant whose arm holds one falls back to its own build, as "vet finding";
// the one build runs again without it.
func oneBuildVetted(root, pkg string, plan []mutant, build func(overlay, out string) string, vet func(overlay string) map[string][]int) (map[int]fallbackKind, string) {
	fell, out := oneBuildOut(root, pkg, plan, build)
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
	fell, out = oneBuildOut(root, pkg, rest, build)
	for n := range vetted {
		fell[n] = "vet finding"
	}
	return fell, out
}

// vetLines runs go vet over pkg with overlay (#1272) and gives, for each
// switched file it rejects, the lines of its findings: the posn fields of
// vet's JSON, file:line:col, after the "# pkg" lines vet writes before each
// package. vet may replay a cached run's output, whose posn names that run's
// folder, so a file is the overlay's folder joined with posn's base name.
func vetLines(pkg, overlay string) map[string][]int {
	b, _ := exec.Command("go", "vet", "-json", "-overlay="+overlay, "./"+pkg).CombinedOutput()
	var body strings.Builder
	for _, l := range strings.SplitAfter(string(b), "\n") {
		if !strings.HasPrefix(l, "#") {
			body.WriteString(l)
		}
	}
	lines := map[string][]int{}
	dec := json.NewDecoder(strings.NewReader(body.String()))
	for {
		var pkgs map[string]map[string]json.RawMessage
		if dec.Decode(&pkgs) != nil {
			return lines
		}
		for _, analyzers := range pkgs {
			for _, raw := range analyzers {
				var diags []struct{ Posn string }
				_ = json.Unmarshal(raw, &diags) // an analyzer's {"error": …} has no findings
				for _, d := range diags {
					fileLine := d.Posn[:strings.LastIndex(d.Posn, ":")]
					i := strings.LastIndex(fileLine, ":")
					if filepath.Base(filepath.Dir(fileLine[:i])) == filepath.Base(filepath.Dir(overlay)) { // only a switched file holds an arm
						n, _ := strconv.Atoi(fileLine[i+1:])
						file := filepath.Join(filepath.Dir(overlay), filepath.Base(fileLine[:i]))
						lines[file] = append(lines[file], n)
					}
				}
			}
		}
	}
}

// armAt is the mutant whose arm of the switched file src holds line
// (#1272), and false when no arm does: mutantAt's, for the line's start, as
// render sets each arm on lines of its own.
func armAt(src []byte, line int) (int, bool) {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", src, 0) // render's output
	return mutantAt(file, &ast.Ident{NamePos: fset.File(file.Pos()).LineStart(line)})
}
