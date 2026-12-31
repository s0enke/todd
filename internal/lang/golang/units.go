package golang

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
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
// nil: the helper reads them from stdin, null for every unit (#1808).
func (Go) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	const file = ".todd-units/main.go"
	var names []struct{ Package, Test string }
	if only != nil {
		names = []struct{ Package, Test string }{} // none, which is not null
	}
	for _, u := range only {
		names = append(names, struct{ Package, Test string }{u.Package, u.Test})
	}
	asked, _ := json.Marshal(names) // strings only: cannot fail
	return &lang.Analysis{
		Files: map[string][]byte{file: unitsSrc},
		Argv:  trimpath("go", "run", "./"+file, limit.String()),
		Stdin: asked,
	}
}

// ParseUnits reads the helper's JSON.
func (Go) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	var out struct {
		lang.CoverageMap
		Units []struct { // the map's, with what tells why one broke (#2096)
			lang.Unit
			Outside bool     // it failed, and no test of it did
			Output  []string // what it printed, if it failed
		}
		Times   *lang.MapTimes // the map's own is not in JSON
		NoBuild string         // a package that does not build; "": none known (#2059)
	}
	err := json.Unmarshal(stdout, &out)
	if out.NoBuild != "" {
		err = fmt.Errorf("go %w: %s", lang.ErrNoBuild, out.NoBuild)
	}
	for _, u := range out.Units {
		if u.Outside {
			u.Broke = "package-failed"
		}
		for _, line := range u.Output {
			if cause := crashOf(line); cause != "" {
				u.Broke = cause
				break
			}
		}
		out.CoverageMap.Units = append(out.CoverageMap.Units, u.Unit)
	}
	out.CoverageMap.Times = out.Times
	return out.CoverageMap, err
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
// It asks limit once per go test call, with that call's units (Q84).
// The calls run side by side (parallelCalls, #458).
// The variables of its script, and of the scripts of FirstFailureCommand and
// FirstPassCommand, start with todd_, a prefix todd keeps for itself: a
// project must not give its tests a variable with that prefix (#1654).
func (Go) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	of := runGroups(units)
	var runs []string
	for r := range of {
		runs = append(runs, r)
	}
	slices.Sort(runs)
	argv := []string{"sh", "-c", parallelCalls, "sh"}
	for _, r := range runs {
		var pkgs []string
		for _, u := range of[r] {
			pkgs = append(pkgs, u.Package)
		}
		argv = append(argv, r, strings.Join(slices.Compact(slices.Sorted(slices.Values(pkgs))), " "), limit(of[r]).String())
	}
	return argv
}

// parallelCalls is UnitsCommand's script: its go test calls side by side,
// at most nproc at once (#458). Each call's pattern, packages and timeout go
// to files of their own; xargs gets only the calls' indexes, as it would
// parse the quotes in a pattern. The calls whose packages include the root
// package (go list's for the working dir) run one after another as one
// xargs item, started first (#301: root tests fail under parallel load).
// Each call writes its own stdout and stderr files; they are printed in the
// calls' order, so the test events stay whole lines in the order of a
// serial run. A call xargs never started (it stops when one dies by a
// signal) prints nothing. The exit status is non-zero if any call failed.
// The inner shell gets the files' directory as its first argument, never
// through the environment: the script exports none of its variables
// (#1637). A shell keeps a name exported that the environment already
// holds, so each name starts with todd_, the prefix UnitsCommand reserves
// (#1654).
const parallelCalls = `todd_d=$(mktemp -d); todd_root=$(go list -e -f '{{.ImportPath}}' . 2>/dev/null); todd_n=0; todd_lane=; : >"$todd_d/items"; ` +
	`while [ $# -gt 0 ]; do todd_n=$((todd_n+1)); printf %s "$1" >"$todd_d/$todd_n.run"; printf %s "$2" >"$todd_d/$todd_n.pkgs"; ` +
	`printf %s "$3" >"$todd_d/$todd_n.limit"; : >"$todd_d/$todd_n.out"; : >"$todd_d/$todd_n.err"; ` +
	`case " $2 " in *" ${todd_root:-/} "*) todd_lane="$todd_lane${todd_lane:+:}$todd_n";; *) echo $todd_n >>"$todd_d/items";; esac; shift 3; done; ` +
	`{ [ -z "$todd_lane" ] || echo "$todd_lane"; cat "$todd_d/items"; } | xargs -n1 -P "$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN)" sh -c ` +
	`'todd_d=$1; todd_st=0; for todd_i in $(echo "$2" | tr : " "); do go test -json -trimpath -count=1 -timeout "$(cat "$todd_d/$todd_i.limit")" ` +
	`-run "$(cat "$todd_d/$todd_i.run")" $(cat "$todd_d/$todd_i.pkgs") >"$todd_d/$todd_i.out" 2>"$todd_d/$todd_i.err" || todd_st=$?; done; exit $todd_st' sh "$todd_d"; todd_st=$?; ` +
	`todd_i=0; while [ $todd_i -lt $todd_n ]; do todd_i=$((todd_i+1)); cat "$todd_d/$todd_i.out"; cat "$todd_d/$todd_i.err" >&2; done; rm -rf "$todd_d"; exit $todd_st`

// runLoop is the script of the go test calls of a units command: go test
// with flags for each -run pattern, its packages and its timeout, then
// after each call, and the last failed call's exit status.
func runLoop(flags, then string) string {
	return `todd_st=0; ` + loop(`[ $# -gt 0 ]`, flags, then) + `; exit $todd_st`
}

// loop is a while loop of runLoop's go test calls: one per pattern,
// packages and timeout while cond holds, then after each.
func loop(cond, flags, then string) string {
	return `while ` + cond + `; do go test -json -trimpath -count=1` + flags + ` -timeout "$3"` +
		` -run "$1" $2 ` + then + `; shift 3; done`
}

// runGroups are UnitsCommand's go test calls for units: each -run pattern
// with the units it runs.
func runGroups(units []lang.Unit) map[string][]lang.Unit {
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
	for key, levels := range groups {
		of[levelPattern(levels)] = grouped[key]
	}
	return of
}

// runPatterns are the -run patterns, sorted, UnitsCommand runs tests of one
// package by (#1148).
func runPatterns(tests []string) []string {
	var units []lang.Unit
	for _, t := range tests {
		units = append(units, lang.Unit{Test: t})
	}
	return slices.Sorted(maps.Keys(runGroups(units)))
}

// without is tests, less those in out.
func without(tests, out []string) []string {
	return slices.DeleteFunc(slices.Clone(tests), func(t string) bool { return slices.Contains(out, t) })
}

// FirstFailureCommand is UnitsCommand that stops at the first failing test
// (Q80): go test -failfast, and no go test after a failed one.
func (g Go) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := g.UnitsCommand(limit, units)
	argv[2] = runLoop(" -failfast", "|| { todd_st=$?; break; }")
	return argv
}

// FirstPassCommand is UnitsCommand for units, then for each whole-package
// unit of first alone, in the given order, until one passes (#418).
func (g Go) FirstPassCommand(limit func([]lang.Unit) time.Duration, units, first []lang.Unit) []string {
	argv := g.UnitsCommand(limit, units)
	argv[2] = `todd_st=0; ` + loop(`[ "$1" != -- ]`, "", "|| todd_st=$?") + `; shift; ` +
		loop(`[ $# -gt 0 ]`, "", "&& break || todd_st=$?") + `; exit $todd_st` // "--": no pattern is it
	argv = append(argv, "--")
	for _, u := range first {
		argv = append(argv, "", u.Package, limit([]lang.Unit{u}).String())
	}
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

// listedPackage is one package of go list's JSON stream.
type listedPackage struct {
	ImportPath, ForTest, Dir, Name                  string
	Module                                          struct{ Dir string }
	Match, Deps, Imports, TestImports, XTestImports []string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles    []string
	InvalidGoFiles                                  []string
	IgnoredGoFiles, IgnoredOtherFiles               []string
	SFiles, SwigFiles, SwigCXXFiles                 []string
	EmbedFiles, TestEmbedFiles, XTestEmbedFiles     []string
	Error                                           *struct{}
}

// listPackages reads go list's JSON stream: each listed package by its
// import path.
func listPackages(stdout []byte) (map[string]listedPackage, error) {
	all := map[string]listedPackage{}
	d := json.NewDecoder(bytes.NewReader(stdout))
	for {
		var p listedPackage
		err := d.Decode(&p)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		all[p.ImportPath] = p
	}
	return all, nil
}

// ParseDeps reads go list's JSON stream. The module's own packages are those
// the pattern matched; a test import of one is matched too, and listed.
func (Go) ParseDeps(stdout []byte) (map[string][]string, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for name, p := range modulePackages(all) {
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

// ParseBuildDeps reads the same stream as ParseDeps, but each package of
// the project lists only what its own build links, not what its tests
// import (#716).
func (Go) ParseBuildDeps(stdout []byte) (map[string][]string, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for name, p := range modulePackages(all) {
		out[name] = append([]string{name}, p.Deps...)
	}
	return out, nil
}

// modulePackages are the module's own packages of a listed stream: those the
// pattern matched, without their test variants.
func modulePackages(all map[string]listedPackage) map[string]listedPackage {
	own := map[string]listedPackage{}
	for name, p := range all {
		if len(p.Match) > 0 && p.ForTest == "" {
			own[name] = p
		}
	}
	return own
}

// unitResults reads `go test -json` events: whether each test and data set
// passed, by package and name (#229). One without a pass or fail event (the
// run stopped first, or its build failed) is absent. A package whose tests
// do not build is (package, "") false (#221).
func unitResults(stdout []byte) map[lang.UnitID]bool {
	out := map[lang.UnitID]bool{}
	for ev := range events(stdout) {
		if ev.Test != "" && (ev.Action == "pass" || ev.Action == "fail") {
			out[lang.UnitID{ev.Package, ev.Test}] = ev.Action == "pass"
		}
		if ev.FailedBuild != "" {
			out[lang.UnitID{ev.Package, ""}] = false
		}
	}
	return out
}

func (Go) UnitResults(stdout []byte) map[lang.UnitID]bool { return unitResults(stdout) }

// FailedOutput reads `go test -json` events: the output lines of each failed
// test, data set or package, keyed like UnitResults (#802).
func (Go) FailedOutput(stdout []byte) []lang.Failure {
	lines := map[lang.UnitID][]string{}
	built := map[string][]string{} // the compiler's output by build (#827)
	var out []lang.Failure
	for ev := range events(stdout) {
		k := lang.UnitID{ev.Package, ev.Test}
		switch ev.Action {
		case "build-output":
			built[ev.ImportPath] = append(built[ev.ImportPath], strings.TrimSuffix(ev.Output, "\n"))
		case "output":
			lines[k] = append(lines[k], strings.TrimSuffix(ev.Output, "\n"))
		case "fail":
			out = append(out, lang.Failure{Package: ev.Package, Test: ev.Test, Lines: append(built[ev.FailedBuild], lines[k]...)})
			delete(lines, k) // a later run of it has its own (#827)
		}
	}
	var m struct { // a map run: the units helper's own output
		Units []struct {
			Package, Test string
			Failed        bool
			Output        []string
		}
	}
	if json.Unmarshal(stdout, &m) == nil {
		for _, u := range m.Units {
			if u.Failed {
				out = append(out, lang.Failure{Package: u.Package, Test: u.Test, Lines: u.Output})
			}
		}
	}
	return out
}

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

// NamedTestsCommand is TestCommand for only the tests of these names.
func (Go) NamedTestsCommand(limit time.Duration, tests []string) []string {
	run := "^(" + strings.Join(tests, "|") + ")$"
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", limit.String(), "-run", run, "./..."}
}
