package golang

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed units/main.go
var unitsSrc []byte

// Units runs the embedded units helper: each top-level test alone with
// coverage, binaries it builds included. Only these units, if only is not
// nil: the helper reads them from .todd-units/only.json.
func (Go) Units(timeout string, only []lang.Unit) *lang.Analysis {
	const file = ".todd-units/main.go"
	a := &lang.Analysis{
		Files: map[string][]byte{file: unitsSrc},
		Argv:  trimpath("go", "run", "./"+file, timeout),
	}
	if only != nil {
		var names []struct{ Package, Test string }
		for _, u := range only {
			names = append(names, struct{ Package, Test string }{u.Package, u.Test})
		}
		b, _ := json.Marshal(names) // strings only: cannot fail
		a.Files[".todd-units/only.json"] = b
	}
	return a
}

// UnitsD is Units with the test timeout a duration (Q84).
func (Go) UnitsD(limit time.Duration, only []lang.Unit) *lang.Analysis {
	const file = ".todd-units/main.go"
	a := &lang.Analysis{
		Files: map[string][]byte{file: unitsSrc},
		Argv:  trimpath("go", "run", "./"+file, limit.String()),
	}
	if only != nil {
		var names []struct{ Package, Test string }
		for _, u := range only {
			names = append(names, struct{ Package, Test string }{u.Package, u.Test})
		}
		b, _ := json.Marshal(names) // strings only: cannot fail
		a.Files[".todd-units/only.json"] = b
	}
	return a
}

// ParseUnits reads the helper's JSON.
func (Go) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	var m lang.CoverageMap
	err := json.Unmarshal(stdout, &m)
	return m, err
}

// UnitsCommand is TestCommand for only these tests and data sets. Go matches
// -run level by level ("/"), so one pattern for units of different depths
// runs more than they are (#183): the top-level units share one go test,
// each test with data sets gets its own, cut at its shallowest data set.
// A pattern runs only in the packages whose units need it (#269), as
// gotestsum --rerun-fails pairs a test with its package. The patterns and
// packages are arguments of the script, never quoted into it; import paths
// hold no spaces or glob characters, so a pattern's packages are one
// argument. Extra tests may still run (a test of the same name in another
// package of the pattern, data sets below a cut), which only costs time.
func (Go) UnitsCommand(timeout string, units []lang.Unit) []string {
	in := map[string][]string{}       // pattern -> the packages it runs in
	groups := map[string][][]string{} // test with data sets -> their levels; "" -> top-level units
	pkgs := map[string][]string{}     // the same key -> the units' packages
	for _, u := range units {
		if u.Test == "" { // the whole package: "" matches every test
			in[""] = append(in[""], u.Package)
			continue
		}
		l := strings.Split(u.Test, "/")
		key := ""
		if len(l) > 1 {
			key = l[0]
		}
		groups[key] = append(groups[key], l)
		pkgs[key] = append(pkgs[key], u.Package)
	}
	var runs []string
	for key, levels := range groups {
		in[levelPattern(levels)] = pkgs[key]
	}
	for r := range in {
		runs = append(runs, r)
	}
	slices.Sort(runs)
	argv := []string{"sh", "-c", `st=0; while [ $# -gt 0 ]; do go test -json -trimpath -count=1 -timeout ` + timeout +
		` -run "$1" $2 || st=$?; shift 2; done; exit $st`, "sh"}
	for _, r := range runs {
		argv = append(argv, r, strings.Join(slices.Compact(slices.Sorted(slices.Values(in[r]))), " "))
	}
	return argv
}

// UnitsCommandD is UnitsCommand with a limit per go test call: it asks
// limit once per call, with that call's units (Q84).
func (Go) UnitsCommandD(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	of := map[string][]lang.Unit{}      // pattern -> the units of its go test call
	groups := map[string][][]string{}   // test with data sets -> their levels; "" -> top-level units
	grouped := map[string][]lang.Unit{} // the same key -> its units
	for _, u := range units {
		if u.Test == "" { // the whole package: "" matches every test
			of[""] = append(of[""], u)
			continue
		}
		l := strings.Split(u.Test, "/")
		key := ""
		if len(l) > 1 {
			key = l[0]
		}
		groups[key] = append(groups[key], l)
		grouped[key] = append(grouped[key], u)
	}
	var runs []string
	for key, levels := range groups {
		of[levelPattern(levels)] = grouped[key]
	}
	for r := range of {
		runs = append(runs, r)
	}
	slices.Sort(runs)
	argv := []string{"sh", "-c", `st=0; while [ $# -gt 0 ]; do go test -json -trimpath -count=1 -timeout "$3"` +
		` -run "$1" $2 || st=$?; shift 3; done; exit $st`, "sh"}
	for _, r := range runs {
		var pkgs []string
		for _, u := range of[r] {
			pkgs = append(pkgs, u.Package)
		}
		argv = append(argv, r, strings.Join(slices.Compact(slices.Sorted(slices.Values(pkgs))), " "), limit(of[r]).String())
	}
	return argv
}

// FirstFailureCommand is UnitsCommand that stops at the first failing test
// (Q80): go test -failfast, and no go test after a failed one.
func (g Go) FirstFailureCommand(timeout string, units []lang.Unit) []string {
	argv := g.UnitsCommand(timeout, units)
	argv[2] = `st=0; while [ $# -gt 0 ]; do go test -json -trimpath -count=1 -failfast -timeout ` + timeout +
		` -run "$1" $2 || { st=$?; break; }; shift 2; done; exit $st`
	return argv
}

// FirstFailureCommandD is FirstFailureCommand with a limit per go test
// call, as UnitsCommandD.
func (g Go) FirstFailureCommandD(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := g.UnitsCommandD(limit, units)
	argv[2] = `st=0; while [ $# -gt 0 ]; do go test -json -trimpath -count=1 -failfast -timeout "$3"` +
		` -run "$1" $2 || { st=$?; break; }; shift 3; done; exit $st`
	return argv
}

// levelPattern is a -run pattern for these test names (split at "/"): each
// level allows the names any of them has there, down to the shallowest.
func levelPattern(levels [][]string) string {
	depth := len(levels[0])
	for _, l := range levels {
		depth = min(depth, len(l))
	}
	parts := make([]string, depth)
	for i := range parts {
		var names []string
		for _, l := range levels {
			names = append(names, regexp.QuoteMeta(l[i]))
		}
		slices.Sort(names)
		parts[i] = "^(" + strings.Join(slices.Compact(names), "|") + ")$"
	}
	return strings.Join(parts, "/")
}

// DepsCommand lists every package of the module with its dependencies.
func (Go) DepsCommand() []string {
	return []string{"go", "list", "-e", "-deps", "-test", "-json", "./..."}
}

// ParseDeps reads go list's JSON stream. The module's own packages are those
// the pattern matched; a test import of one is matched too, and listed.
func (Go) ParseDeps(stdout []byte) (map[string][]string, error) {
	type pkg struct {
		ImportPath, ForTest                    string
		Match, Deps, TestImports, XTestImports []string
	}
	all := map[string]pkg{}
	d := json.NewDecoder(bytes.NewReader(stdout))
	for {
		var p pkg
		err := d.Decode(&p)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		all[p.ImportPath] = p
	}
	out := map[string][]string{}
	for name, p := range all {
		if len(p.Match) == 0 || p.ForTest != "" {
			continue
		}
		deps := append([]string{name}, p.Deps...)
		for _, i := range slices.Concat(p.TestImports, p.XTestImports) {
			deps = append(append(deps, i), all[i].Deps...)
		}
		for _, d := range all[name+".test"].Deps { // the test binary, go list's name for it
			if f := all[d].ForTest; f != "" {
				d = f
			}
			deps = append(deps, d)
		}
		out[name] = deps
	}
	return out, nil
}

// unitResults reads `go test -json` events: whether each test and data set
// passed, by package and name (#229). One without a pass or fail event (the
// run stopped first, or its build failed) is absent. A package whose tests
// do not build is (package, "") false (#221).
func unitResults(stdout []byte) map[[2]string]bool {
	out := map[[2]string]bool{}
	for ev := range events(stdout) {
		if ev.Test != "" && (ev.Action == "pass" || ev.Action == "fail") {
			out[[2]string{ev.Package, ev.Test}] = ev.Action == "pass"
		}
		if ev.FailedBuild != "" {
			out[[2]string{ev.Package, ""}] = false
		}
	}
	return out
}

func (Go) UnitResults(stdout []byte) map[[2]string]bool { return unitResults(stdout) }

// packageTimes reads `go test -json` events: each package's final pass or
// fail event, its Elapsed (seconds, a float: rounded to ms) and result
// (#515).
func packageTimes(stdout []byte) map[string]lang.PackageTime {
	out := map[string]lang.PackageTime{}
	for ev := range events(stdout) {
		if ev.Test == "" && (ev.Action == "pass" || ev.Action == "fail") {
			elapsed := time.Duration(ev.Elapsed * float64(time.Second)).Round(time.Millisecond)
			out[ev.Package] = lang.PackageTime{Elapsed: elapsed, Passed: ev.Action == "pass"}
		}
	}
	return out
}

func (Go) PackageTimes(stdout []byte) map[string]lang.PackageTime { return packageTimes(stdout) }

// NamedTestsCommandD is NamedTestsCommand with the limit a duration (Q84).
func (Go) NamedTestsCommandD(limit time.Duration, tests []string) []string {
	run := "^(" + strings.Join(tests, "|") + ")$"
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", limit.String(), "-run", run, "./..."}
}

// NamedTestsCommand is TestCommand for only the tests of these names.
func (Go) NamedTestsCommand(timeout string, tests []string) []string {
	run := "^(" + strings.Join(tests, "|") + ")$"
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout, "-run", run, "./..."}
}
