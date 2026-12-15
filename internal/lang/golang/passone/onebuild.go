package main

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// switchedRun runs one switched mutant against the one-build binary bin in dir
// (#1118): TODD_MUTANT in the environment selects the mutant's cases, and it
// runs the mutant's own tests under its own limit, the outcome read as a
// verdict. A plan that carries todd's -run patterns (#1148) runs once per
// pattern, and the first verdict other than escaped decides. run is injected
// so a test fakes the exec.
func switchedRun(dir, bin string, m mutant, run func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome) string {
	return patternRun(dir, bin, []string{"TODD_MUTANT=" + strconv.Itoa(m.N)}, m, run)
}

// patternRun runs m against the test binary bin in dir with env under m's own
// limit, once per -run pattern todd planned for it (#1148), or once with every
// test when the plan carries none; the first verdict other than escaped
// decides.
func patternRun(dir, bin string, env []string, m mutant, run func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome) string {
	limit := time.Duration(m.LimitMs) * time.Millisecond
	patterns := m.Runs
	if len(patterns) == 0 {
		patterns = []string{""}
	}
	for _, p := range patterns {
		if v := verdict(run(dir, limit, env, bin, "-test.run="+p, "-test.failfast")); v != "escaped" {
			return v
		}
	}
	return "escaped"
}

// oneBuild switches the plan's mutants into the package and builds it once
// (#1118). Each mutant's overlay (the file's source with its diff applied) is
// read and grouped by the file it mutates; switchFile folds the switchable ones
// into that file and reports the rest as fallbacks. A toddMutant variable is
// added to each mutated file's package so a run can select a mutant by
// TODD_MUTANT; the built package pkg may be another, whose tests import it
// (#1148). The build
// runs once over the combined overlay; a non-empty build output is a failed one
// build, so every mutant falls back to its own build. The returned set is the
// mutants the build folded in; build is injected so a test fakes it.
func oneBuild(root, pkg string, plan []mutant, build func(overlay, out string) string) (map[int]bool, bool) {
	fell, failed := oneBuildFell(root, pkg, plan, build)
	switched := map[int]bool{}
	for _, m := range plan {
		if _, fellBack := fell[m.N]; !fellBack {
			switched[m.N] = true
		}
	}
	return switched, failed
}

// oneBuildFell switches the plan's mutants into the package and builds it
// once (#1118). Each mutant's overlay (the file's source with its diff
// applied) is read and grouped by the file it mutates; switchFile folds the
// switchable ones into that file and reports the rest as fallbacks. A
// toddMutant variable is added to each mutated file's package so a run can
// select a mutant by TODD_MUTANT; the built package pkg may be another, whose
// tests import it (#1148). The build runs once over the combined overlay; a
// non-empty build output is a failed one build, so every mutant falls back to
// its own build. The returned map is the kind of each mutant that fell back
// (#1165): the planner's reason, or "no overlay replace" for a mutant whose
// overlay replaces no file, so the planner never saw it. build is injected so
// a test fakes it.
func oneBuildFell(root, pkg string, plan []mutant, build func(overlay, out string) string) (map[int]fallbackKind, bool) {
	return oneBuildTyped(root, pkg, plan, build, typeInfo)
}

// oneBuildTyped is oneBuildFell with typeOf, which type-checks a package dir
// under root, in place of typeInfo.
func oneBuildTyped(root, pkg string, plan []mutant, build func(overlay, out string) string, typeOf func(root, pkg string) (*typed, error)) (map[int]fallbackKind, bool) {
	fell := map[int]fallbackKind{}
	byFile := map[string][]mutantOverlay{}
	for _, m := range plan {
		var ov struct{ Replace map[string]string }
		_ = load(filepath.Join(".todd-passone", "overlays", strconv.Itoa(m.N)+".json"), &ov)
		if len(ov.Replace) == 0 {
			fell[m.N] = "no overlay replace"
		}
		for file, path := range ov.Replace {
			src, _ := os.ReadFile(path)
			byFile[file] = append(byFile[file], mutantOverlay{m.N, src})
		}
	}
	replace := map[string]string{}
	typedBy := map[string]*typed{} // by package dir, nil for one with none
	for file, muts := range byFile {
		orig, _ := os.ReadFile(file)
		dir := filepath.Dir(file)
		// A non-boolean expression site switches with its go/types type, from
		// the file's own package (#1105); one go list will not list has none.
		var typer exprTyper
		ti, seen := typedBy[dir]
		if !seen { // each package once, not once per mutated file of it (#1259)
			ti, _ = typeOf(root, dir) // none on an error
			typedBy[dir] = ti
		}
		if ti != nil {
			typer = func(s, e int) (string, string) { return ti.typeAt(filepath.Base(file), s, e) }
		}
		src, fbs := switchFile(orig, muts, typer)
		for _, fb := range fbs {
			fell[fb.n] = fb.reason
		}
		tmp := filepath.Join(".todd-passone", "sw_"+strings.ReplaceAll(file, "/", "_"))
		writeFile(tmp, []byte(src))
		replace[file] = tmp
		// The toddMutant variable goes into the mutated file's own package,
		// which need not be the tested one (#1148).
		mv := filepath.Join(".todd-passone", "sw_toddmutant_"+strings.ReplaceAll(dir, "/", "_")+".go")
		writeFile(mv, []byte(mutantVar(packageName(orig))))
		replace[filepath.Join(dir, "toddmutant.go")] = mv
	}
	ovPath := filepath.Join(".todd-passone", "sw_overlay.json")
	b, _ := json.Marshal(struct{ Replace map[string]string }{replace})
	writeFile(ovPath, b)
	out := filepath.Join(root, ".todd-passone", "bin", "onebuild")
	return fell, build(ovPath, out) != ""
}

// oneBuildOut is oneBuildFell with the build's own output in place of the
// failed flag (#1266): empty when the one build compiled.
func oneBuildOut(root, pkg string, plan []mutant, build func(overlay, out string) string) (map[int]fallbackKind, string) {
	return oneBuildOutTyped(root, pkg, plan, build, typeInfo)
}

// oneBuildOutTyped is oneBuildOut with typeOf in place of typeInfo.
func oneBuildOutTyped(root, pkg string, plan []mutant, build func(overlay, out string) string, typeOf func(root, pkg string) (*typed, error)) (map[int]fallbackKind, string) {
	var output string
	fell, _ := oneBuildTyped(root, pkg, plan, func(overlay, out string) string {
		output = build(overlay, out)
		return output
	}, typeOf)
	return fell, output
}

// firstLines is at most the first n lines of out, without its final newline:
// the head of a failed one build's output (#1266).
func firstLines(out string, n int) []string {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	return lines[:min(len(lines), n)]
}

// writeFile writes data to path, creating or truncating it, like main's report
// write and so without an explicit mode (os.Create's default, as the shadow is
// todd's own).
func writeFile(path string, data []byte) {
	f, _ := os.Create(path)
	_, _ = f.Write(data)
	_ = f.Close()
}

// packageName is the package clause of a Go source file; the toddMutant file
// the one build adds must name the same package. Source that does not parse
// yields the empty string, which no production file does.
func packageName(src []byte) string {
	f, _ := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.PackageClauseOnly)
	return f.Name.Name
}
