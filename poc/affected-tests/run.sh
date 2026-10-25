#!/bin/sh
# PoC for ADR 0007 / Q4: which tests does each test-selection rule pick on
# real changes, how long do they run, and do they catch the tests that fail?
#
#   full      every test
#   union     dirty tests + map(changed funcs) + import graph(changed packages)
#   fallback  dirty tests + map(changed funcs) + import graph only for the
#             packages whose change the map cannot answer (new function,
#             change outside any function, a non-Go file the build sees)
#
# Usage: TODD_EXEC='docker compose run --rm -T go' ./run.sh <empty work dir>
# Every Go command runs through $TODD_EXEC from a work dir holding compose.yaml
# (mounted at /w). Trees come from git archive; the repo is never changed.
set -eu
work=$1
repo=$(cd "$(dirname "$0")/../.." && pwd)
main=7a01a82                                    # synthetic edits apply to this main
real="f5bf190 d5b02ab 150237b 263a358 9f4fefb" # real commits, baseline = parent
timeout=5m

tree() { # tree <rev> <dir>: the tracked files of rev
	mkdir -p "$2"
	git -C "$repo" archive "$1" | tar -x -C "$2"
}

# edit <file> <old> <new>: replace a fixed string once; fail if it is not there.
edit() {
	cp "$1" "$1.orig"
	OLD=$2 NEW=$3 perl -0pi -e 's/\Q$ENV{OLD}\E/$ENV{NEW}/' "$1"
	if cmp -s "$1" "$1.orig"; then echo "edit did not apply: $1" >&2; exit 1; fi
	rm "$1.orig"
}

# The analysis tool lives in a copy of main, so it uses todd's own
# lang.CoverageMap, Go.Tests and Go.UnitsCommand.
mkdir -p "$work/build/.affected" "$work/out"
tree "$main" "$work/build"
cp "$repo/compose.yaml" "$work/build/"
cat >"$work/build/.affected/main.go" <<'EOF'
// Command affected compares test-selection rules on one change.
//
//	affected scenario <name> <base dir> <changed dir> <map.json> <out.json> <timeout>
//	affected table <out.json>...
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

var g golang.Go

type rule struct {
	Name     string
	Units    int      // units selected (map units, plus new dirty tests)
	Whole    []string // packages run whole (import graph)
	Partial  int      // units run by UnitsCommand, outside whole packages
	Seconds  float64
	Commands int
	Failed   []string // failing tests in this run
	Missed   []string // failing tests of the full run this run did not fail
}

type result struct {
	Name, Base, Changed string
	ChangedFuncs        []string // file:func, changed or deleted
	NewFuncs            []string
	Outside             []string // files changed outside functions (imports not counted)
	Imports             []string // files whose imports changed
	Other               []string // non-Go or package-less files the build may see
	Ignored             []string // other changed files (docs)
	DirtyFiles          []string
	DirtyTests          []string
	MapUnits, MapFailed int
	NoImportsUnits      int // fallback units if import changes did not count
	MapOnly             int // units of dirty + map(changed funcs) alone, never run
	MapOnlyMissed       []string
	Rules               []rule
}

type gopkg struct {
	ImportPath, Dir                    string
	Imports, TestImports, XTestImports []string
	TestGoFiles, XTestGoFiles          []string
}

func main() {
	var err error
	switch os.Args[1] {
	case "scenario":
		err = scenario(os.Args[2], os.Args[3], os.Args[4], os.Args[5], os.Args[6], os.Args[7])
	case "table":
		err = table(os.Args[2:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func key(pkg, test string) string { return pkg + " " + test }

func scenario(name, base, changed, mapFile, out, timeout string) error {
	b, err := os.ReadFile(mapFile)
	if err != nil {
		return err
	}
	m, err := g.ParseUnits(b)
	if err != nil {
		return err
	}
	pkgs, err := list(changed)
	if err != nil {
		return err
	}
	r := result{Name: name, Base: base, Changed: changed, MapUnits: len(m.Units)}
	byDir := map[string]string{} // dir relative to the root -> package
	for p, d := range m.Packages {
		byDir[d] = p
	}
	for _, p := range pkgs {
		byDir[p.dir] = p.ImportPath
	}
	nearest := func(file string) string {
		for dir := path.Dir(file); ; dir = path.Dir(dir) {
			if p, ok := byDir[dir]; ok {
				return p
			}
			if dir == "." {
				return ""
			}
		}
	}

	files, err := diff(base, changed)
	if err != nil {
		return err
	}
	var blocks []lang.Block // changed functions, in the baseline's lines
	changedPkgs, fallbackPkgs, noImportPkgs := map[string]bool{}, map[string]bool{}, map[string]bool{}
	dirty := map[string]lang.Unit{}
	for _, f := range files {
		pkg, inPkg := byDir[path.Dir(f)]
		switch kind := g.Classify(f); {
		case kind == lang.Test && inPkg:
			r.DirtyFiles = append(r.DirtyFiles, f)
			src, err := os.ReadFile(filepath.Join(changed, f))
			if err != nil {
				continue // deleted: its tests are gone
			}
			tests, err := g.Tests(src)
			if err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
			for t := range tests {
				r.DirtyTests = append(r.DirtyTests, pkg+"."+t)
				found := false
				for _, u := range m.Units {
					if u.Package == pkg && (u.Test == t || strings.HasPrefix(u.Test, t+"/")) {
						dirty[key(u.Package, u.Test)], found = u, true
					}
				}
				if !found {
					dirty[key(pkg, t)] = lang.Unit{Package: pkg, Test: t}
				}
			}
		case kind == lang.Production && inPkg:
			d, err := compare(filepath.Join(base, f), filepath.Join(changed, f))
			if err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
			changedPkgs[pkg] = true
			for _, fn := range d.changed {
				r.ChangedFuncs = append(r.ChangedFuncs, f+":"+fn.key)
				blocks = append(blocks, lang.Block{File: f, From: fn.from, To: fn.to})
			}
			for _, k := range d.added {
				r.NewFuncs = append(r.NewFuncs, f+":"+k)
			}
			if d.outside {
				r.Outside = append(r.Outside, f)
			}
			if d.imports {
				r.Imports = append(r.Imports, f)
			}
			if len(d.added) > 0 || d.outside {
				fallbackPkgs[pkg], noImportPkgs[pkg] = true, true
			}
			if d.imports {
				fallbackPkgs[pkg] = true
			}
		default:
			// Outside any package's Go files: counts if the build or the tests
			// may see it (testdata, an embedded file, a .go file in no package).
			seen := kind != lang.Other || slices.Contains(strings.Split(f, "/"), "testdata") || slices.Contains(m.Embedded, f)
			p := nearest(f)
			if !seen || p == "" {
				r.Ignored = append(r.Ignored, f)
				continue
			}
			r.Other = append(r.Other, f)
			changedPkgs[p], fallbackPkgs[p], noImportPkgs[p] = true, true, true
		}
	}
	slices.Sort(r.DirtyTests)

	byMap := map[string]lang.Unit{}
	for _, u := range m.Units {
		if u.Failed {
			r.MapFailed++
		}
		if u.Failed || ranAny(u.Ran, blocks) {
			byMap[key(u.Package, u.Test)] = u
		}
	}
	importers := graph(pkgs)
	sel := func(whole map[string]bool) map[string]lang.Unit {
		s := maps.Clone(dirty)
		maps.Copy(s, byMap)
		for _, u := range m.Units {
			if whole[u.Package] {
				s[key(u.Package, u.Test)] = u
			}
		}
		return s
	}
	all := map[string]bool{}
	for _, p := range pkgs {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) > 0 {
			all[p.ImportPath] = true
		}
	}
	r.NoImportsUnits = len(sel(importers(noImportPkgs)))

	// Warm the build cache, so no rule pays for compiling the tree.
	warm := exec.Command("go", "test", "-count=1", "-run", "^$", "./...")
	warm.Dir, warm.Env = changed, env()
	_ = warm.Run()

	var full map[string]bool
	for _, x := range []struct {
		name  string
		whole map[string]bool
	}{{"full", all}, {"union", importers(changedPkgs)}, {"fallback", importers(fallbackPkgs)}} {
		units := sel(x.whole)
		ru := rule{Name: x.name, Units: len(units)}
		var argvs [][]string
		if x.name == "full" {
			argvs = append(argvs, g.TestCommand(timeout))
		} else {
			if len(x.whole) > 0 {
				ru.Whole = slices.Sorted(maps.Keys(x.whole))
				argvs = append(argvs, append([]string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout}, ru.Whole...))
			}
			var rest []lang.Unit
			for _, k := range slices.Sorted(maps.Keys(units)) {
				if !x.whole[units[k].Package] {
					rest = append(rest, units[k])
				}
			}
			ru.Partial = len(rest)
			if len(rest) > 0 {
				argvs = append(argvs, g.UnitsCommand(timeout, rest))
			}
		}
		failed := map[string]bool{}
		start := time.Now()
		for _, argv := range argvs {
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir, cmd.Env = changed, env()
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			_ = cmd.Run() // failures come from the events
			if err := failures(stdout.Bytes(), failed); err != nil {
				return fmt.Errorf("%s %s: %w", name, x.name, err)
			}
		}
		ru.Seconds = time.Since(start).Seconds()
		ru.Commands = len(argvs)
		ru.Failed = leaves(failed)
		if x.name == "full" {
			full = failed
		}
		for _, f := range leaves(full) {
			if !failed[f] {
				ru.Missed = append(ru.Missed, f)
			}
		}
		if x.name == "full" {
			// Dirty tests and map alone, not run: a failure counts as
			// selected if a unit is it, above it or below it.
			only := sel(nil)
			r.MapOnly = len(only)
			for _, f := range ru.Failed {
				hit := false
				for _, u := range only {
					k := key(u.Package, u.Test)
					hit = hit || k == f || strings.HasPrefix(f, k+"/") || strings.HasPrefix(k, f+"/")
				}
				if !hit {
					r.MapOnlyMissed = append(r.MapOnlyMissed, f)
				}
			}
		}
		r.Rules = append(r.Rules, ru)
		fmt.Fprintf(os.Stderr, "%s %s: %d units, %.0fs, %d failed, %d missed\n", name, x.name, ru.Units, ru.Seconds, len(ru.Failed), len(ru.Missed))
	}
	j, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, j, 0o644)
}

// env is the caller's, without GOCOVERDIR (as todd runs its tools, #171).
func env() []string {
	return slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "GOCOVERDIR=") })
}

// ranAny: a block of ran lies in one of funcs (as covcache.Stale decides).
func ranAny(ran, funcs []lang.Block) bool {
	for _, b := range ran {
		for _, f := range funcs {
			if b.File == f.File && f.From <= b.From && b.To <= f.To {
				return true
			}
		}
	}
	return false
}

type listed struct {
	gopkg
	dir string // relative to the root
}

func list(root string) ([]listed, error) {
	cmd := exec.Command("go", "list", "-json", "./...")
	cmd.Dir, cmd.Env = root, env()
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var pkgs []listed
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p gopkg
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(abs, p.Dir)
		if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, listed{p, filepath.ToSlash(rel)})
	}
	return pkgs, nil
}

// graph returns importers: the packages with tests whose test binary
// imports one of the given packages, directly or not (test imports
// included), or that are one of them.
func graph(pkgs []listed) func(map[string]bool) map[string]bool {
	imports := map[string][]string{}
	for _, p := range pkgs {
		imports[p.ImportPath] = p.Imports
	}
	reach := map[string]map[string]bool{} // test package -> packages its test binary builds
	for _, p := range pkgs {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
			continue
		}
		seen := map[string]bool{}
		var walk func(string)
		walk = func(q string) {
			if seen[q] {
				return
			}
			seen[q] = true
			for _, i := range imports[q] {
				walk(i)
			}
		}
		walk(p.ImportPath)
		for _, i := range slices.Concat(p.TestImports, p.XTestImports) {
			walk(i)
		}
		reach[p.ImportPath] = seen
	}
	return func(changed map[string]bool) map[string]bool {
		out := map[string]bool{}
		for t, seen := range reach {
			for c := range changed {
				if seen[c] {
					out[t] = true
				}
			}
		}
		return out
	}
}

// diff lists the files (relative, slash-separated) that differ between the
// trees, added and removed ones included.
func diff(a, b string) ([]string, error) {
	fa, err := walk(a)
	if err != nil {
		return nil, err
	}
	fb, err := walk(b)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range slices.Sorted(maps.Keys(fa)) {
		if v, ok := fb[p]; !ok || v != fa[p] {
			out = append(out, p)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(fb)) {
		if _, ok := fa[p]; !ok {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out, nil
}

func walk(root string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == ".todd-units") {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		var c []byte
		if d.Type()&fs.ModeSymlink != 0 {
			t, err := os.Readlink(p)
			c = []byte("symlink " + t)
			if err != nil {
				return err
			}
		} else if c, err = os.ReadFile(p); err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(c)
		return nil
	})
	return files, err
}

type fn struct {
	key, src string
	from, to int
}

type decls struct {
	pkg     string
	funcs   map[string]fn
	other   []string // every other declaration, printed without comments
	imports []string
}

// parse reads a Go file's declarations; a missing file has none.
func parse(file string) (decls, error) {
	d := decls{funcs: map[string]fn{}}
	src, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution)
	if err != nil {
		return d, err
	}
	d.pkg = f.Name.Name
	inits := 0
	for _, decl := range f.Decls {
		var buf bytes.Buffer
		if fd, ok := decl.(*ast.FuncDecl); ok {
			c := *fd
			c.Doc = nil
			if err := format.Node(&buf, fset, &c); err != nil {
				return d, err
			}
			k := fd.Name.Name
			if fd.Recv != nil {
				k = recv(fd.Recv.List[0].Type) + "." + k
			}
			if k == "init" {
				k = "init#" + strconv.Itoa(inits)
				inits++
			}
			d.funcs[k] = fn{k, buf.String(), fset.Position(fd.Pos()).Line, fset.Position(fd.End()).Line}
			continue
		}
		if err := format.Node(&buf, fset, decl); err != nil {
			return d, err
		}
		if gd := decl.(*ast.GenDecl); gd.Tok == token.IMPORT {
			d.imports = append(d.imports, buf.String())
		} else {
			d.other = append(d.other, buf.String())
		}
	}
	return d, nil
}

func recv(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.StarExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		default:
			return e.(*ast.Ident).Name
		}
	}
}

type delta struct {
	changed          []fn // changed or deleted, with the baseline's lines
	added            []string
	outside, imports bool
}

func compare(base, changed string) (delta, error) {
	a, err := parse(base)
	if err != nil {
		return delta{}, err
	}
	b, err := parse(changed)
	if err != nil {
		return delta{}, err
	}
	var d delta
	for _, k := range slices.Sorted(maps.Keys(a.funcs)) {
		if f, ok := b.funcs[k]; !ok || f.src != a.funcs[k].src {
			d.changed = append(d.changed, a.funcs[k])
		}
	}
	for _, k := range slices.Sorted(maps.Keys(b.funcs)) {
		if _, ok := a.funcs[k]; !ok {
			d.added = append(d.added, k)
		}
	}
	d.outside = a.pkg != b.pkg || !slices.Equal(a.other, b.other)
	d.imports = !slices.Equal(a.imports, b.imports)
	return d, nil
}

// failures adds the tests that failed in go test -json events to failed
// ("pkg test"; "pkg " for a package that failed without a failing test).
func failures(events []byte, failed map[string]bool) error {
	dec := json.NewDecoder(bytes.NewReader(events))
	for dec.More() {
		var e struct{ Action, Package, Test string }
		if err := dec.Decode(&e); err != nil {
			return err
		}
		if e.Action == "fail" && e.Package != "" {
			failed[key(e.Package, e.Test)] = true
		}
	}
	return nil
}

// leaves are the failures with no failing test below them.
func leaves(failed map[string]bool) []string {
	var out []string
	for f := range failed {
		below := false
		for g := range failed {
			if g != f && strings.HasPrefix(g, f) && (strings.HasSuffix(f, " ") || strings.HasPrefix(g, f+"/")) {
				below = true
				break
			}
		}
		if !below {
			out = append(out, f)
		}
	}
	slices.Sort(out)
	return out
}

func table(files []string) error {
	fmt.Println("| scenario | changed funcs | new funcs | outside | dirty tests | units full / union / fallback (map only) | seconds full / union / fallback | failing tests (full) | missed union / fallback (map only) |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var r result
		if err := json.Unmarshal(b, &r); err != nil {
			return err
		}
		outside := slices.Concat(r.Outside, r.Other)
		for _, i := range r.Imports {
			outside = append(outside, i+" (imports)")
		}
		u, s, mi := make([]string, 3), make([]string, 3), make([]string, 3)
		for i, ru := range r.Rules {
			u[i] = strconv.Itoa(ru.Units)
			s[i] = fmt.Sprintf("%.0f", ru.Seconds)
			mi[i] = strconv.Itoa(len(ru.Missed))
		}
		fmt.Printf("| %s | %d | %d | %s | %d | %s (%d) | %s | %d | %s (%d) |\n", r.Name, len(r.ChangedFuncs), len(r.NewFuncs),
			orNone(outside), len(r.DirtyTests), strings.Join(u, " / "), r.MapOnly, strings.Join(s, " / "), len(r.Rules[0].Failed),
			strings.Join(mi[1:], " / "), len(r.MapOnlyMissed))
	}
	return nil
}

func orNone(s []string) string {
	if len(s) == 0 {
		return "-"
	}
	return strings.Join(s, ", ")
}
EOF
(cd "$work/build" && $TODD_EXEC sh -c 'gofmt -l .affected; go vet ./.affected && go build -o affected ./.affected')

# One group per baseline: its map is built once, its scenarios share it.
group() { # group <name> <base rev>
	d=$work/$1
	tree "$2" "$d/base"
	cp "$repo/compose.yaml" "$work/build/affected" "$d/"
	cp "$work/build/internal/lang/golang/units/main.go" "$d/units.go"
}
scenarios=""
for c in $real; do
	group "g-$c" "$c^"
	tree "$c" "$work/g-$c/changed-$c"
	scenarios="$scenarios g-$c:$c"
done

group g-main "$main"
for s in a-check-func b-judge-type c-judge-newfunc d-covcache-func; do
	cp -R "$work/g-main/base" "$work/g-main/changed-$s"
done
w=$work/g-main
# (a) a function body in internal/check: amber before becomes red before.
edit "$w/changed-a-check-func/internal/check/check.go" \
	'judge.Transition(lang.Production, judge.State{Result: lang.Amber}' \
	'judge.Transition(lang.Production, judge.State{Result: lang.Red}'
# (b) outside any function: the verdict's JSON names its cause "code".
# (Swapping two constants of judge.Next fails no test: every use is by name.)
edit "$w/changed-b-judge-type/internal/judge/judge.go" \
	'`json:"cause"`' \
	'`json:"code"`'
# (c) a new function and a call to it from an existing one.
edit "$w/changed-c-judge-newfunc/internal/judge/judge.go" \
	'		return Allow("refactor")' \
	'		return Allow(refactorCause())'
printf '\nfunc refactorCause() string { return "refactored" }\n' >>"$w/changed-c-judge-newfunc/internal/judge/judge.go"
# (d) a bug in internal/covcache: a block on a function's first line no longer counts.
edit "$w/changed-d-covcache-func/internal/covcache/covcache.go" \
	'f.From <= b.From && b.To <= f.To' \
	'f.From < b.From && b.To <= f.To'
scenarios="$scenarios g-main:a-check-func g-main:b-judge-type g-main:c-judge-newfunc g-main:d-covcache-func"

for grp in $(printf '%s\n' $scenarios | cut -d: -f1 | uniq); do
	names=$(printf '%s\n' $scenarios | grep "^$grp:" | cut -d: -f2 | tr '\n' ' ')
	(cd "$work/$grp" && $TODD_EXEC sh -c '
		set -e
		if [ ! -s map.json ]; then
			mkdir -p base/.todd-units && cp units.go base/.todd-units/main.go
			start=$(date +%s)
			(cd base && GOFLAGS="-trimpath $GOFLAGS" go run ./.todd-units/main.go '"$timeout"' >../map.json)
			echo "map: $(( $(date +%s) - start ))s" >map.time
			rm -rf base/.todd-units
		fi
		for n in '"$names"'; do ./affected scenario $n base changed-$n map.json out-$n.json 20m; done')
	cp "$work/$grp"/out-*.json "$work/out/"
done

(cd "$work/build" && rm -rf out && cp -R "$work/out" out && $TODD_EXEC sh -c './affected table $(ls out/*.json)') | tee "$work/table.md"
