// Command spike214 is the proof of concept for #214, option 2: a coverage
// map keyed by the n-th statement inside a function, with no line numbers.
// Scratch code, not for the repo.
package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: spike214 m1|tool|perturb|m2|m3|m4|m5 ...")
		os.Exit(2)
	}
	cmds := map[string]func([]string) error{"m1": m1, "cross": cross, "tool": toolCmd, "perturb": perturb, "m2": m2, "m3": m3, "m4": m4, "m5": m5}
	run, ok := cmds[os.Args[1]]
	if !ok {
		fmt.Fprintln(os.Stderr, "spike214: unknown command", os.Args[1])
		os.Exit(2)
	}
	if err := run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "spike214:", err)
		os.Exit(1)
	}
}

// Pos is a place in a file as a cover profile names it: line and byte column.
type Pos struct{ Line, Col int }

func (p Pos) before(q Pos) bool { return p.Line < q.Line || p.Line == q.Line && p.Col < q.Col }

func (p Pos) String() string { return fmt.Sprintf("%d.%d", p.Line, p.Col) }

// CBlock is a cover block: [From, To) and its statement count.
type CBlock struct {
	From, To Pos
	N        int
}

func (b CBlock) String() string { return fmt.Sprintf("%s,%s n=%d", b.From, b.To, b.N) }

func sortBlocks(bs []CBlock) {
	slices.SortFunc(bs, func(a, b CBlock) int {
		return cmp.Or(cmp.Compare(a.From.Line, b.From.Line), cmp.Compare(a.From.Col, b.From.Col), cmp.Compare(a.To.Line, b.To.Line), cmp.Compare(a.To.Col, b.To.Col), cmp.Compare(a.N, b.N))
	})
}

// blockAt is the index of the block of sorted bs that holds p, or -1.
func blockAt(bs []CBlock, p Pos) int {
	i := sort.Search(len(bs), func(i int) bool { return p.before(bs[i].From) }) - 1
	if i >= 0 && p.before(bs[i].To) {
		return i
	}
	return -1
}

// profileBlocks reads cover profiles: each file, as the profile names it,
// with its blocks, each once, sorted. With ran, only blocks with a count.
func profileBlocks(paths []string, ran bool) (map[string][]CBlock, error) {
	seen := map[string]map[CBlock]bool{}
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			line := sc.Text()
			colon := strings.LastIndex(line, ":")
			if strings.HasPrefix(line, "mode:") || colon < 0 {
				continue
			}
			var b CBlock
			var count int
			if _, err := fmt.Sscanf(line[colon+1:], "%d.%d,%d.%d %d %d", &b.From.Line, &b.From.Col, &b.To.Line, &b.To.Col, &b.N, &count); err != nil {
				_ = f.Close()
				return nil, fmt.Errorf("%s: %q: %w", p, line, err)
			}
			if ran && count == 0 {
				continue
			}
			file := line[:colon]
			if seen[file] == nil {
				seen[file] = map[CBlock]bool{}
			}
			seen[file][b] = true
		}
		_ = f.Close()
		if err := sc.Err(); err != nil {
			return nil, err
		}
	}
	out := map[string][]CBlock{}
	for file, set := range seen {
		for b := range set {
			out[file] = append(out[file], b)
		}
		sortBlocks(out[file])
	}
	return out, nil
}

// asCode: copied from todd's units helper (internal/lang/golang/units).
func asCode(src []byte) (out []byte, wrappers []string, keep bool, err error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "", src, parser.ParseComments)
	if err != nil {
		return nil, nil, false, err
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			keep = keep || c.Pos() < f.Package && constraint.IsGoBuild(c.Text)
		}
	}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		keep = keep || ok && isTest(fd.Name.Name, "Example")
	}
	type edit struct {
		at       int
		old, new string
	}
	edits := []edit{{fs.Position(f.Name.Pos()).Offset, f.Name.Name, strings.TrimSuffix(f.Name.Name, "_test")}}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if keep || !ok || fd.Recv != nil || !isTest(fd.Name.Name, "Test", "Benchmark", "Fuzz") {
			continue
		}
		p := fd.Type.Params.List[0]
		v, typ := p.Names[0].Name, string(src[fs.Position(p.Type.Pos()).Offset:fs.Position(p.Type.End()).Offset])
		edits = append(edits, edit{fs.Position(fd.Name.Pos()).Offset, fd.Name.Name, "cov" + fd.Name.Name})
		wrappers = append(wrappers, fmt.Sprintf("func %s(%s %s) { cov%s(%s) }", fd.Name.Name, v, typ, fd.Name.Name, v))
	}
	out = src
	for _, e := range slices.Backward(edits) {
		out = slices.Concat(out[:e.at], []byte(e.new), out[e.at+len(e.old):])
	}
	return out, wrappers, keep, nil
}

func isTest(name string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		rest, ok := strings.CutPrefix(name, prefix)
		if ok && (rest == "" || !unicode.IsLower([]rune(rest)[0])) {
			return true
		}
	}
	return false
}

// Stmt is a statement cover counts, or may count.
type Stmt struct {
	Pos    Pos
	Off    int
	Kind   string
	Extra  string // "": an element of a statement list (2a). "elseif", "labeled": what cover counts besides (2a+)
	Label  bool   // a labeled statement cover splits: the label counts in the block before (2a+)
	Before Pos    // the byte before Pos
	FnKey  string
	// Its number in its function, statements in source order from 0: by
	// rule 2a (-1 for an Extra) and by 2a+.
	OrdBase, OrdPlus int
}

// Fn is a FuncDecl with its key in todd's Go Shape.
type Fn struct {
	Key       string
	Name      string
	From, To  int // offsets
	Line, End int
}

// Info is a source file as coverage instruments it.
type Info struct {
	Src   []byte // a test file: as code (asCode)
	Kept  bool   // a test file asCode keeps as a test file: not instrumented
	Funcs []Fn
	Stmts []Stmt
	tf    *token.File
	file  *ast.File
}

func recvType(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.StarExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		case *ast.Ident:
			return x.Name
		default:
			return "?"
		}
	}
}

func isControl(s ast.Stmt) bool {
	switch s.(type) {
	case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.SelectStmt, *ast.TypeSwitchStmt:
		return true
	}
	return false
}

func (in *Info) off(p token.Pos) int { return in.tf.Offset(p) }

func (in *Info) toPos(off int) Pos {
	p := in.tf.PositionFor(in.tf.Pos(off), false)
	return Pos{p.Line, p.Column}
}

func (in *Info) posOff(p Pos) int {
	if p.Line > in.tf.LineCount() {
		return in.tf.Size()
	}
	return min(in.tf.Offset(in.tf.LineStart(p.Line))+p.Col-1, in.tf.Size())
}

// keyAt is the key of the function that holds the offset: todd's Shape key
// of a FuncDecl; "var <name>" for a function literal in a declaration.
func (in *Info) keyAt(off int) string {
	i := sort.Search(len(in.Funcs), func(i int) bool { return in.Funcs[i].From > off }) - 1
	if i >= 0 && off < in.Funcs[i].To {
		return in.Funcs[i].Key
	}
	for _, d := range in.file.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || in.off(g.Pos()) > off || off >= in.off(g.End()) {
			continue
		}
		for _, s := range g.Specs {
			if vs, ok := s.(*ast.ValueSpec); ok && in.off(vs.Pos()) <= off && off < in.off(vs.End()) {
				return g.Tok.String() + " " + vs.Names[0].Name
			}
		}
		return g.Tok.String() + " ?"
	}
	return "?"
}

func (in *Info) add(s ast.Stmt, extra string) {
	off := in.off(s.Pos())
	in.Stmts = append(in.Stmts, Stmt{Pos: in.toPos(off), Off: off, Kind: strings.TrimPrefix(fmt.Sprintf("%T", s), "*ast."), Extra: extra, Before: in.toPos(max(off-1, 0))})
}

// analyze parses a source file: its functions and its counted statements.
func analyze(orig []byte, test bool) (*Info, error) {
	in := &Info{Src: orig}
	f0, err := parser.ParseFile(token.NewFileSet(), "", orig, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var keys, names []string
	inits := 0
	for _, d := range f0.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		key := fn.Name.Name
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			key = recvType(fn.Recv.List[0].Type) + "." + key
		}
		if key == "init" {
			key = "init#" + strconv.Itoa(inits)
			inits++
		}
		keys, names = append(keys, key), append(names, fn.Name.Name)
	}
	if test {
		out, _, keep, err := asCode(orig)
		if err != nil {
			return nil, err
		}
		in.Kept = keep
		in.Src = out
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", in.Src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	in.tf, in.file = fset.File(f.Package), f
	i := 0
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			in.Funcs = append(in.Funcs, Fn{Key: keys[i], Name: names[i], From: in.off(fn.Pos()), To: in.off(fn.End()), Line: in.toPos(in.off(fn.Pos())).Line, End: in.toPos(in.off(fn.End())).Line})
			i++
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		var list []ast.Stmt
		switch n := n.(type) {
		case *ast.BlockStmt:
			list = n.List
		case *ast.CaseClause:
			list = n.Body
		case *ast.CommClause:
			list = n.Body
		case *ast.IfStmt:
			if e, ok := n.Else.(*ast.IfStmt); ok {
				in.add(e, "elseif")
			}
		}
		for _, s := range list {
			switch s.(type) {
			case *ast.CaseClause, *ast.CommClause:
				continue
			}
			in.add(s, "")
			if l, ok := s.(*ast.LabeledStmt); ok && !isControl(l.Stmt) {
				in.Stmts[len(in.Stmts)-1].Label = true
				in.add(l.Stmt, "labeled")
			}
		}
		return true
	})
	sort.SliceStable(in.Stmts, func(i, j int) bool { return in.Stmts[i].Off < in.Stmts[j].Off })
	ob, op := map[string]int{}, map[string]int{}
	for i := range in.Stmts {
		s := &in.Stmts[i]
		s.FnKey = in.keyAt(s.Off)
		s.OrdPlus = op[s.FnKey]
		op[s.FnKey]++
		s.OrdBase = -1
		if s.Extra == "" {
			s.OrdBase = ob[s.FnKey]
			ob[s.FnKey]++
		}
	}
	return in, nil
}

// Key is a block's key by option 2b: its function and the numbers of its
// statements, [Ord, Ord+N), counted over the function's cover blocks in
// source order. Z tells apart the blocks with no statement at one Ord.
type Key struct {
	Func   string
	Ord, N int
	Z      int
}

// keys are the keys of the sorted blocks of a file.
func (in *Info) keys(bs []CBlock) []Key {
	cum, zeros := map[string]int{}, map[string]int{}
	out := make([]Key, len(bs))
	for i, b := range bs {
		fn := in.keyAt(in.posOff(b.From))
		k := Key{Func: fn, Ord: cum[fn], N: b.N}
		if b.N == 0 {
			zk := fn + "\x00" + strconv.Itoa(k.Ord)
			k.Z = zeros[zk]
			zeros[zk]++
		}
		cum[fn] += b.N
		out[i] = k
	}
	return out
}

var coverBin = sync.OnceValues(func() (string, error) {
	out, err := exec.Command("go", "tool", "-n", "cover").Output()
	return strings.TrimSpace(string(out)), err
})

// toolBlocks is the block list of a source file with no build and no test
// run: go tool cover's own instrumentation (-mode=set -var), its Pos and
// NumStmt tables read from the syntax tree of what it prints. direct runs
// the cover binary without the go command in between.
func toolBlocks(src []byte, direct bool) ([]CBlock, error) {
	dir, err := os.MkdirTemp("", "spike-cover-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	name := filepath.Join(dir, "x.go")
	if err := os.WriteFile(name, src, 0o644); err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "tool", "cover", "-mode=set", "-var=SpikeCover214", name)
	if direct {
		bin, err := coverBin()
		if err != nil {
			return nil, err
		}
		cmd = exec.Command(bin, "-mode=set", "-var=SpikeCover214", name)
	}
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("cover: %w", err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), "", out, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("cover's output: %w", err)
	}
	ints := func(e ast.Expr) ([]uint64, error) {
		var out []uint64
		for _, e := range e.(*ast.CompositeLit).Elts {
			v, err := strconv.ParseUint(e.(*ast.BasicLit).Value, 0, 64)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, s := range g.Specs {
			vs := s.(*ast.ValueSpec)
			if len(vs.Names) != 1 || vs.Names[0].Name != "SpikeCover214" || len(vs.Values) != 1 {
				continue
			}
			var pos, num []uint64
			for _, e := range vs.Values[0].(*ast.CompositeLit).Elts {
				kv := e.(*ast.KeyValueExpr)
				vals, err := ints(kv.Value)
				if err != nil {
					return nil, err
				}
				switch kv.Key.(*ast.Ident).Name {
				case "Pos":
					pos = vals
				case "NumStmt":
					num = vals
				}
			}
			if len(pos) != 3*len(num) {
				return nil, fmt.Errorf("cover's tables: %d positions, %d counts", len(pos), len(num))
			}
			bs := make([]CBlock, len(num))
			for i := range num {
				bs[i] = CBlock{From: Pos{int(pos[3*i]), int(pos[3*i+2] & 0xFFFF)}, To: Pos{int(pos[3*i+1]), int(pos[3*i+2] >> 16)}, N: int(num[i])}
			}
			sortBlocks(bs)
			return bs, nil
		}
	}
	return nil, fmt.Errorf("cover's output: no tables")
}

// FileBlocks is a file of a tree with its block list from the cover tool.
type FileBlocks struct {
	Info   *Info
	Blocks []CBlock
	Keys   []Key
	Err    error
}

// treeBlocks is the block list of each file (relative to root), four at a time.
func treeBlocks(root string, files []string) map[string]*FileBlocks {
	out := map[string]*FileBlocks{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for _, rel := range files {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			fb := &FileBlocks{}
			src, err := os.ReadFile(filepath.Join(root, rel))
			if err == nil {
				fb.Info, err = analyze(src, strings.HasSuffix(rel, "_test.go"))
			}
			if err == nil && !fb.Info.Kept {
				fb.Blocks, err = toolBlocks(fb.Info.Src, true)
			}
			if err == nil {
				fb.Keys = fb.Info.keys(fb.Blocks)
			}
			fb.Err = err
			mu.Lock()
			out[rel] = fb
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

// The patched helper's map (S/w/helper/main.go).
type xBlock struct {
	File                    string
	From, To                int
	FromCol, ToCol, NumStmt int
}

func (b xBlock) cblock() CBlock {
	return CBlock{From: Pos{b.From, b.FromCol}, To: Pos{b.To, b.ToCol}, N: b.NumStmt}
}

type xUnit struct {
	Package, Test string
	Ran           []xBlock
	Failed        bool
	Elapsed, CPU  time.Duration
}

type xMap struct {
	Units    []xUnit
	Unseen   []string
	Packages map[string]string
}

func loadMap(path string) (xMap, error) {
	var m xMap
	b, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// examples keeps the first few of each kind.
type examples map[string][]string

func (e examples) add(kind, format string, args ...any) {
	if len(e[kind]) < 8 {
		e[kind] = append(e[kind], fmt.Sprintf(format, args...))
	}
}

func (e examples) print() {
	for _, k := range sortedKeys(e) {
		fmt.Printf("  examples %s:\n", k)
		for _, x := range e[k] {
			fmt.Printf("    %s\n", x)
		}
	}
}
