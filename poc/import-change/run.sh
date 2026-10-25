#!/bin/sh
# PoC: must an import change trigger the fallback (run every test of the
# packages importing the changed package)? Two rules, on every non-merge
# commit of todd's history that changes the imports of a production file:
#
#   Way 1  package content: an added or removed import counts if it, or a
#          package it depends on, has executable top-level code (func init,
#          or a package-level var whose initializer is not constant;
#          go/types Info.InitOrder)
#   Way 2  binary diff: an import change counts if a test binary or program
#          that builds the package gains or loses a package
#          (go list -deps -test -json ./..., parent tree vs changed tree)
#
# Usage: TODD_EXEC='docker compose run --rm -T go' ./run.sh <empty work dir>
# Go runs through $TODD_EXEC from a work dir holding compose.yaml (mounted
# at /w). The history comes from a bare clone; trees are git archive'd into
# the container's /tmp. The repo is never changed, nothing is built but the
# helper itself.
set -eu
work=$1
repo=$(cd "$(dirname "$0")/../.." && pwd)

mkdir -p "$work/src"
git clone -q --bare "$repo" "$work/repo.git" # HEAD: the repo's current branch
cp "$repo/compose.yaml" "$work/"
printf 'module importchange\n\ngo 1.24\n' >"$work/src/go.mod"
cat >"$work/src/main.go" <<'EOF'
// Command importchange compares two rules for import changes on every
// non-merge commit of a repository (baseline: the first parent):
//
//   - Way 1 (package content): an added or removed import counts if the
//     package or one of its dependencies has executable top-level code.
//   - Way 2 (binary diff): an import change counts if a test binary or
//     program that builds the changed package gains or loses a package.
//
// Usage: importchange <bare repo> <json out>   (markdown table on stdout)
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

var repo string

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-c", "safe.directory=*", "--git-dir", repo}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %v: %w: %s", args, err, stderr.String())
	}
	return out, nil
}

// show returns a file of a revision; a missing file is nil.
func show(rev, file string) []byte {
	out, err := git("cat-file", "blob", rev+":"+file)
	if err != nil {
		return nil
	}
	return out
}

// ---- declarations (as poc/affected-tests compares them) ----

type decls struct {
	pkg     string
	funcs   map[string]string
	other   []string        // other declarations, printed without comments
	imports []string        // printed import decls (today's rule)
	paths   map[string]bool // imported paths
}

func parse(src []byte) (decls, error) {
	d := decls{funcs: map[string]string{}, paths: map[string]bool{}}
	if src == nil {
		return d, nil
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
				k = fmt.Sprintf("init#%d", inits)
				inits++
			}
			d.funcs[k] = buf.String()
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
	for _, s := range f.Imports {
		p := s.Path.Value
		d.paths[p[1:len(p)-1]] = true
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

func setDiff(a, b map[string]bool) []string { // in b, not in a
	var out []string
	for k := range b {
		if !a[k] {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// ---- go list ----

type pkg struct {
	ImportPath, Dir, Name, ForTest string
	GoFiles, CgoFiles              []string
	Imports, Deps                  []string
	ImportMap                      map[string]string
	Standard                       bool
	Module                         *struct{ Main bool }
	Error                          *struct{ Err string }
}

type tree struct {
	rev, dir string
	pkgs     map[string]*pkg
	seconds  float64                    // go list -deps -test
	bins     map[string]map[string]bool // test binary or program -> packages it builds
	binIDs   map[string][]string        // the same, as go list IDs
	errors   int                        // packages go list reports an Error for
}

var trees = map[string]*tree{}
var listSeconds []float64

func load(rev string) (*tree, error) {
	if t, ok := trees[rev]; ok {
		return t, nil
	}
	dir := filepath.Join(os.TempDir(), "ic-trees", rev)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	arch := exec.Command("sh", "-c", `git -c safe.directory='*' --git-dir "$1" archive "$2" | tar -x -C "$3"`, "sh", repo, rev, dir)
	if out, err := arch.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("archive %s: %w: %s", rev, err, out)
	}
	start := time.Now()
	cmd := exec.Command("go", "list", "-e", "-deps", "-test", "-json", "./...")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w: %s", rev, err, stderr.String())
	}
	t := &tree{rev: rev, dir: dir, pkgs: map[string]*pkg{}, seconds: time.Since(start).Seconds(), bins: map[string]map[string]bool{}, binIDs: map[string][]string{}}
	listSeconds = append(listSeconds, t.seconds)
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p pkg
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		t.pkgs[p.ImportPath] = &p
	}
	// Test binaries, and the module's programs: tests may build and run
	// them (todd's scenario tests run cmd/todd).
	for id, p := range t.pkgs {
		if p.Error != nil {
			t.errors++
		}
		test := strings.HasSuffix(id, ".test")
		if p.Name != "main" || p.ForTest != "" || !test && (p.Module == nil || !p.Module.Main) {
			continue
		}
		s := map[string]bool{id: true}
		for _, d := range p.Deps {
			s[t.base(d)] = true
		}
		t.bins[id] = s
		t.binIDs[id] = append([]string{id}, p.Deps...)
	}
	trees[rev] = t
	return t, nil
}

// base strips the test-variant suffix go list documents: "p [q.test]".
func (t *tree) base(id string) string {
	if p, ok := t.pkgs[id]; ok && p.ForTest != "" {
		return strings.TrimSuffix(id, " ["+p.ForTest+".test]")
	}
	return id
}

// initOrder: the order the binary initializes its packages in, as the spec
// defines it since Go 1.21: sorted by import path, repeatedly the first
// package whose imports are all initialized.
func (t *tree) initOrder(bin string) []string {
	imports := map[string][]string{}
	for _, id := range t.binIDs[bin] {
		b := t.base(id)
		imports[b] = nil
		if p := t.pkgs[id]; p != nil {
			for _, i := range p.Imports {
				imports[b] = append(imports[b], t.base(i))
			}
		}
	}
	names := slices.Sorted(maps.Keys(imports))
	done := map[string]bool{}
	var order []string
	for progress := true; progress; {
		progress = false
		for _, n := range names {
			if done[n] || slices.ContainsFunc(imports[n], func(i string) bool { _, in := imports[i]; return in && !done[i] }) {
				continue
			}
			done[n], progress = true, true
			order = append(order, n)
			break
		}
	}
	return order
}

// pkgOf: the main-module package (non-test variant) whose Go files hold file.
func (t *tree) pkgOf(file string) *pkg {
	dir := filepath.Join(t.dir, path.Dir(file))
	name := path.Base(file)
	for _, p := range t.pkgs {
		if p.ForTest == "" && p.Module != nil && p.Module.Main && p.Dir == dir &&
			(slices.Contains(p.GoFiles, name) || slices.Contains(p.CgoFiles, name)) {
			return p
		}
	}
	return nil
}

// ---- Way 1: executable top-level code (go/types InitOrder) ----

type content struct {
	Init     bool   `json:",omitempty"` // a func init
	NonConst int    `json:",omitempty"` // var initializers that are not constant
	Calls    int    `json:",omitempty"` // of those, ones that call a function
	Example  string `json:",omitempty"`
}

func (c content) strict() bool { return c.Init || c.NonConst > 0 }
func (c content) calls() bool  { return c.Init || c.Calls > 0 }

type checked struct {
	tp *types.Package
	c  content
}

var cache = map[string]*checked{}

// key: standard packages are checked once, module packages per revision.
func key(t *tree, id string) string {
	if p := t.pkgs[id]; p != nil && p.Standard {
		return id
	}
	return t.rev + " " + id
}

func check(t *tree, id string) *checked {
	k := key(t, id)
	if c, ok := cache[k]; ok {
		return c
	}
	p := t.pkgs[id]
	res := &checked{}
	cache[k] = res
	if p == nil {
		res.tp = types.NewPackage(id, path.Base(id))
		return res
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, f := range slices.Concat(p.GoFiles, p.CgoFiles) {
		af, err := parser.ParseFile(fset, filepath.Join(p.Dir, f), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		files = append(files, af)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{
		FakeImportC: true,
		Error:       func(error) {}, // cgo and the like: keep going
		Importer: importer(func(path string) (*types.Package, error) {
			if path == "unsafe" {
				return types.Unsafe, nil
			}
			if m, ok := p.ImportMap[path]; ok {
				path = m
			}
			return check(t, path).tp, nil
		}),
	}
	res.tp, _ = conf.Check(id, fset, files, info)
	for _, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == "init" {
				res.c.Init = true
				res.c.Example = "func init"
			}
		}
	}
	for _, in := range info.InitOrder {
		if info.Types[in.Rhs].Value != nil {
			continue
		}
		res.c.NonConst++
		call := false
		ast.Inspect(in.Rhs, func(n ast.Node) bool {
			if ce, ok := n.(*ast.CallExpr); ok {
				tv := info.Types[ce.Fun]
				if !tv.IsType() && !tv.IsBuiltin() {
					call = true
				}
			}
			return !call
		})
		if call {
			res.c.Calls++
		}
		if res.c.Example == "" || (call && res.c.Calls == 1 && !res.c.Init) {
			var buf bytes.Buffer
			_ = format.Node(&buf, fset, in.Rhs)
			s := strings.Join(strings.Fields(buf.String()), " ")
			if len(s) > 40 {
				s = s[:40] + "..."
			}
			res.c.Example = "var " + in.Lhs[0].Name() + " = " + s
		}
	}
	return res
}

type importer func(string) (*types.Package, error)

func (f importer) Import(path string) (*types.Package, error) { return f(path) }

// closure: id and its dependencies (non-test variants).
func closure(t *tree, id string) []string {
	p := t.pkgs[id]
	if p == nil {
		return []string{id}
	}
	return append([]string{id}, p.Deps...)
}

// ---- rows ----

type fileChange struct {
	File           string
	Added, Removed []string // import paths, AST of parent vs child
}

type imported struct {
	Path        string
	Content     content
	ClosureExec int // packages in its closure with executable code (strict)
	ClosureSize int
	Removed     bool `json:",omitempty"`
}

type row struct {
	Commit, Subject, Package string
	Files                    []fileChange
	Added, Removed           []string // package level, go list Imports
	Imported                 []imported
	Bins                     int      // affected test binaries and programs
	NewInBinary, GoneInBin   []string // Way 2
	NewExec                  []string // Way 2 new packages with executable code (strict)
	Outside, NewFuncs        bool     // other reasons for the fallback, same package
	Way1, Way1Calls, Way2    bool     // would trigger the fallback
	InitOrder                []string // binaries whose init order of common packages changed
	CommitOther              bool     // some changed package of the commit has an outside change or a new func
	Note                     string   `json:",omitempty"`
}

func main() {
	repo = os.Args[1]
	start := time.Now()
	defer func() { fmt.Printf("Total run time: %.0f s.\n", time.Since(start).Seconds()) }()
	revs, err := git("rev-list", "--no-merges", "--reverse", "--parents", "HEAD")
	if err != nil {
		fail(err)
	}
	var rows []row
	scanned := 0
	for _, line := range strings.Split(strings.TrimSpace(string(revs)), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue // root commit
		}
		scanned++
		rs, err := commit(f[0], f[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, f[0], err)
			continue
		}
		rows = append(rows, rs...)
	}
	j, _ := json.MarshalIndent(rows, "", "  ")
	if err := os.WriteFile(os.Args[2], j, 0o644); err != nil {
		fail(err)
	}
	report(rows, scanned)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func commit(c, p string) ([]row, error) {
	out, err := git("diff-tree", "-r", "-z", "--no-renames", "--name-only", p, c)
	if err != nil {
		return nil, err
	}
	type change struct {
		file string
		a, b decls
	}
	var changes []change
	importChange := false
	for _, file := range strings.Split(string(out), "\x00") {
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") ||
			slices.Contains(strings.Split(file, "/"), "testdata") {
			continue
		}
		a, err := parse(show(p, file))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		b, err := parse(show(c, file))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		changes = append(changes, change{file, a, b})
		importChange = importChange || !slices.Equal(a.imports, b.imports)
	}
	if !importChange {
		return nil, nil
	}
	tp, err := load(p)
	if err != nil {
		return nil, err
	}
	tc, err := load(c)
	if err != nil {
		return nil, err
	}
	subject, _ := git("log", "-1", "--format=%s", c)
	byPkg := map[string]*row{}
	var order []string
	for _, ch := range changes {
		pk := tc.pkgOf(ch.file)
		if pk == nil {
			pk = tp.pkgOf(ch.file)
		}
		if pk == nil {
			continue // not built in the main module (nested module, build tag)
		}
		r := byPkg[pk.ImportPath]
		if r == nil {
			r = &row{Commit: c[:7], Subject: strings.TrimSpace(string(subject)), Package: pk.ImportPath}
			byPkg[pk.ImportPath] = r
			order = append(order, pk.ImportPath)
		}
		if !slices.Equal(ch.a.imports, ch.b.imports) {
			r.Files = append(r.Files, fileChange{ch.file, setDiff(ch.a.paths, ch.b.paths), setDiff(ch.b.paths, ch.a.paths)})
		}
		r.Outside = r.Outside || (ch.a.pkg != ch.b.pkg && ch.a.pkg != "" && ch.b.pkg != "") || !slices.Equal(ch.a.other, ch.b.other)
		for k := range ch.b.funcs {
			if _, ok := ch.a.funcs[k]; !ok {
				r.NewFuncs = true
			}
		}
	}
	other := false
	for _, r := range byPkg {
		other = other || r.Outside || r.NewFuncs
	}
	var rows []row
	for _, id := range order {
		r := byPkg[id]
		if len(r.Files) == 0 {
			continue // the package changed, but not its imports
		}
		pa, pb := tp.pkgs[id], tc.pkgs[id]
		if pa == nil || pb == nil {
			r.Note = "package new or deleted"
		}
		ia, ib := map[string]bool{}, map[string]bool{}
		if pa != nil {
			for _, i := range pa.Imports {
				ia[i] = true
			}
		}
		if pb != nil {
			for _, i := range pb.Imports {
				ib[i] = true
			}
		}
		r.Added, r.Removed = setDiff(ia, ib), setDiff(ib, ia)
		// Way 2 counts what this package's own import change brings in or drops.
		var depsA, depsB []string
		for _, i := range r.Added {
			depsB = append(depsB, closure(tc, i)...)
		}
		for _, i := range r.Removed {
			depsA = append(depsA, closure(tp, i)...)
		}

		// Way 1: content of each added (child tree) or removed (parent tree)
		// import and of its closure.
		for _, x := range []struct {
			t     *tree
			paths []string
			gone  bool
		}{{tc, r.Added, false}, {tp, r.Removed, true}} {
			for _, ip := range x.paths {
				im := imported{Path: ip, Content: check(x.t, ip).c, Removed: x.gone}
				for _, d := range closure(x.t, ip) {
					im.ClosureSize++
					c := check(x.t, d).c
					if c.strict() {
						im.ClosureExec++
					}
					r.Way1Calls = r.Way1Calls || c.calls()
				}
				r.Imported = append(r.Imported, im)
				r.Way1 = r.Way1 || im.ClosureExec > 0
			}
		}

		// Way 2: test binaries that build the package, parent vs child.
		newIn, gone := map[string]bool{}, map[string]bool{}
		for _, bin := range slices.Sorted(maps.Keys(tc.bins)) {
			sb := tc.bins[bin]
			sa, ok := tp.bins[bin]
			if !sb[id] && !(ok && sa[id]) {
				continue
			}
			r.Bins++
			if !ok {
				r.Note = strings.TrimSpace(r.Note + " new binary " + bin)
				continue // new: a new test package's tests are all dirty
			}
			for _, d := range depsB {
				if !sa[d] {
					newIn[d] = true
				}
			}
			for _, d := range depsA {
				if !sb[d] {
					gone[d] = true
				}
			}
			// Same packages, different init order? (Commit-wide, not only
			// this package's change.) Compare the packages both have.
			oa, ob := tp.initOrder(bin), tc.initOrder(bin)
			oa = slices.DeleteFunc(oa, func(n string) bool { return !sb[n] })
			ob = slices.DeleteFunc(ob, func(n string) bool { return !sa[n] })
			if !slices.Equal(oa, ob) {
				r.InitOrder = append(r.InitOrder, short([]string{bin}))
			}
		}
		r.NewInBinary = slices.Sorted(maps.Keys(newIn))
		r.GoneInBin = slices.Sorted(maps.Keys(gone))
		for _, d := range r.NewInBinary {
			if check(tc, d).c.strict() {
				r.NewExec = append(r.NewExec, d)
			}
		}
		r.Way2 = len(r.NewInBinary)+len(r.GoneInBin) > 0
		r.CommitOther = other
		rows = append(rows, *r)
	}
	return rows, nil
}

func short(ps []string) string {
	if len(ps) == 0 {
		return "-"
	}
	var out []string
	for _, p := range ps {
		out = append(out, strings.TrimPrefix(p, "github.com/s0enke/todd/"))
	}
	return strings.Join(out, ", ")
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func report(rows []row, scanned int) {
	fmt.Println("| commit | package | files | + imports (Way 1: first exec decl; closure exec/size) | - imports | binaries | new / gone in them | Way 1 | Way 1 calls | Way 2 | init order changed | outside / new func | import-only |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|---|---|---|")
	var n, w1, w1c, w2, only, only1, only1c, only2, onlyAdd2 int
	commits, onlyCommits := map[string]bool{}, map[string]bool{}
	var reorder []string      // Way 2 says nothing new, but the init order changed
	left := map[string]bool{} // commits with a row that still falls back under Way 2
	for _, r := range rows {
		n++
		commits[r.Commit] = true
		var files []string
		for _, f := range r.Files {
			files = append(files, path.Base(f.File))
		}
		var add []string
		for _, im := range r.Imported {
			if im.Removed {
				continue
			}
			v := "no code"
			if im.Content.strict() {
				v = "`" + strings.ReplaceAll(im.Content.Example, "|", `\|`) + "`"
			}
			add = append(add, fmt.Sprintf("%s (%s; %d/%d)", strings.TrimPrefix(im.Path, "github.com/s0enke/todd/"), v, im.ClosureExec, im.ClosureSize))
		}
		addS := "-"
		if len(add) > 0 {
			addS = strings.Join(add, "; ")
		}
		other := r.Outside || r.NewFuncs
		bin := short(r.NewInBinary) + " / " + short(r.GoneInBin)
		if r.Note != "" {
			bin += " (" + r.Note + ")"
		}
		fmt.Printf("| %s | %s | %s | %s | %s | %d | %s | %s | %s | %s | %s | %s / %s | %s |\n", r.Commit, short([]string{r.Package}),
			strings.Join(files, ", "), addS, short(r.Removed), r.Bins, bin, yes(r.Way1), yes(r.Way1Calls), yes(r.Way2), short(r.InitOrder), yes(r.Outside), yes(r.NewFuncs), yes(!other))
		if r.Way1 {
			w1++
		}
		if r.Way1Calls {
			w1c++
		}
		if r.Way2 {
			w2++
		}
		if !r.Way2 && len(r.InitOrder) > 0 {
			reorder = append(reorder, r.Commit+" "+short([]string{r.Package}))
		}
		if r.Way2 || r.CommitOther {
			left[r.Commit] = true
		}
		if !other {
			only++
			onlyCommits[r.Commit] = true
			if r.Way1 {
				only1++
			}
			if r.Way1Calls {
				only1c++
			}
			if r.Way2 {
				only2++
			}
			if len(r.NewInBinary) > 0 {
				onlyAdd2++
			}
		}
	}
	var saved []string
	for c := range onlyCommits {
		if !left[c] {
			saved = append(saved, c)
		}
	}
	slices.Sort(saved)
	fmt.Println()
	fmt.Printf("Commits scanned (non-merge, with a parent): %d. With an import change in a main-module production file: %d commits, %d package rows; %d rows have no other fallback reason (import-only).\n\n", scanned, len(commits), n, only)
	fmt.Printf("| rule | rows that fall back (of %d) | import-only rows that fall back (of %d) |\n|---|---|---|\n", n, only)
	fmt.Printf("| today (any import change) | %d | %d |\n", n, only)
	fmt.Printf("| Way 1 strict (init or non-constant var in the closure) | %d | %d |\n", w1, only1)
	fmt.Printf("| Way 1 calls (init or var calling a func in the closure) | %d | %d |\n", w1c, only1c)
	fmt.Printf("| Way 2 (package added to or removed from a test binary) | %d | %d |\n", w2, only2)
	fmt.Printf("| Way 2, additions only | - | %d |\n\n", onlyAdd2)
	fmt.Printf("Commits with an import-only row: %d; with Way 2, %d of them need no fallback at all: %s.\n\n",
		len(onlyCommits), len(saved), strings.Join(saved, " "))
	fmt.Printf("Rows where Way 2 finds no new package but an affected binary initializes its packages in another order: %d (%s).\n\n", len(reorder), strings.Join(reorder, ", "))
	if len(listSeconds) > 0 {
		sort.Float64s(listSeconds)
		total := 0.0
		for _, s := range listSeconds {
			total += s
		}
		errs := 0
		for _, rev := range slices.Sorted(maps.Keys(trees)) {
			errs += trees[rev].errors
			for _, id := range slices.Sorted(maps.Keys(trees[rev].pkgs)) {
				if e := trees[rev].pkgs[id].Error; e != nil {
					fmt.Fprintf(os.Stderr, "go list error %s %s: %s\n", rev[:7], id, e.Err)
				}
			}
		}
		fmt.Printf("go list -e -deps -test -json ./...: %d trees, %.1f s total, min %.2f / median %.2f / max %.2f s per tree; %d package errors.\n",
			len(listSeconds), total, listSeconds[0], listSeconds[len(listSeconds)/2], listSeconds[len(listSeconds)-1], errs)
	}
}
EOF
(cd "$work" && $TODD_EXEC sh -c 'cd src && gofmt -l . && go vet . && go build -o /tmp/importchange . && cd .. && /tmp/importchange repo.git rows.json') | tee "$work/table.md"
