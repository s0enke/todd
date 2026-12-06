package main

// plan: from mutago's listing (report.json of an --exec=true run), write
// one instrumented copy of the package's production files (mutant
// schemata) as a go build overlay, plus a per-mutant overlay for each
// mutant a switch can't hold.
//
// Each mutant's site comes from mutago's own diff: apply it, parse both
// files, walk the two ASTs in parallel and take the deepest node pair that
// holds every difference. The mutated branch is mutago's node, printed, so
// the mutated semantics are mutago's by construction. Then climb from that
// pair to the nearest node a run-time switch can hold:
//   expr   func() T { switch toddMutant { case N: return M }; return O }()
//   stmt   if toddMutant == N { M } else { O }
//   block  { if toddMutant == N { M... } else { O... } }   (keeps := scope)
//   clause case x: if toddMutant == N { M... } else { O... }
// A mutant that doesn't type-check alone (with the package's own tests) is
// what mutago skips as "build failed": dropped. A site whose instrumented
// package doesn't type-check, or that sits at package level, falls back to
// today's per-mutant build.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
)

type listEntry struct {
	ID      string
	Mutator struct {
		MutatorName       string
		OriginalFilePath  string
		OriginalStartLine int
	}
	Diff string
}

// Mutant is one planned mutant.
type Mutant struct {
	N        int    `json:"n"` // TODD_MUTANT value, 1-based in listing order
	ID       string `json:"id"`
	Mutator  string `json:"mutator"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Status   string `json:"status"`           // schemata | skipped | fallback
	Kind     string `json:"kind,omitempty"`   // expr | stmt | block | clause
	Reason   string `json:"reason,omitempty"` // why skipped or fallback
	Overlay  string `json:"overlay,omitempty"`
	SiteNode string `json:"site_node,omitempty"` // node type of the first differing pair
	Climbed  int    `json:"climbed,omitempty"`   // levels climbed to a switchable node
	ConstCtx bool   `json:"const_ctx,omitempty"` // the site sat in a const/type context
}

type pkgInfo struct {
	dir, importPath string
	prod, tests     []string // file names
	exports         map[string]string
	src             map[string][]byte // name -> content (prod and tests)
}

func goList(root, pkg string) (*pkgInfo, error) {
	cmd := exec.Command("go", "list", "-e", "-export", "-deps", "-test", "-json=ImportPath,Export,Dir,GoFiles,TestGoFiles,ForTest", "./"+pkg)
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	pi := &pkgInfo{exports: map[string]string{}, src: map[string][]byte{}}
	dec := json.NewDecoder(bytes.NewReader(out))
	want := filepath.Join(root, pkg)
	for {
		var p struct {
			ImportPath, Export, Dir, ForTest string
			GoFiles, TestGoFiles             []string
		}
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		if p.Dir == want && p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test") {
			pi.dir, pi.importPath, pi.prod, pi.tests = p.Dir, p.ImportPath, p.GoFiles, p.TestGoFiles
		}
		if p.Export != "" && p.ForTest == "" {
			pi.exports[p.ImportPath] = p.Export
		}
	}
	for _, f := range append(append([]string{}, pi.prod...), pi.tests...) {
		b, err := os.ReadFile(filepath.Join(pi.dir, f))
		if err != nil {
			return nil, err
		}
		pi.src[f] = b
	}
	return pi, nil
}

func (pi *pkgInfo) importer(fset *token.FileSet) types.Importer {
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		f, ok := pi.exports[path]
		if !ok {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(f)
	})
}

// check type-checks the package (production and internal test files) with
// override contents; it returns the first error, the files and the info.
func (pi *pkgInfo) check(override map[string][]byte, extra map[string][]byte) (error, *token.FileSet, map[string]*ast.File, *types.Info) {
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	var list []*ast.File
	names := append(append([]string{}, pi.prod...), pi.tests...)
	for n := range extra {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		src, ok := override[n]
		if !ok {
			src, ok = extra[n]
		}
		if !ok {
			src = pi.src[n]
		}
		f, err := parser.ParseFile(fset, filepath.Join(pi.dir, n), src, parser.ParseComments)
		if err != nil {
			return err, fset, nil, nil
		}
		files[n] = f
		list = append(list, f)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	var first error
	conf := types.Config{Importer: pi.importer(fset), Error: func(err error) {
		if first == nil {
			first = err
		}
	}}
	_, _ = conf.Check(pi.importPath, fset, list, info)
	return first, fset, files, info
}

// --- the parallel AST walk ---

type pair struct{ a, b ast.Node }

var posType = reflect.TypeOf(token.Pos(0))
var nodeType = reflect.TypeOf((*ast.Node)(nil)).Elem()

func skipField(f reflect.StructField) bool {
	switch f.Name {
	case "Obj", "Scope", "Doc", "Comment", "Comments", "Unresolved", "Imports", "FileStart", "FileEnd", "GoVersion":
		return true
	}
	return f.Type == posType
}

// equal compares two AST values, ignoring positions and comments.
func equal(a, b reflect.Value) bool {
	if a.Kind() != b.Kind() {
		return false
	}
	switch a.Kind() {
	case reflect.Interface, reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		if a.Kind() == reflect.Interface && a.Elem().Type() != b.Elem().Type() {
			return false
		}
		return equal(a.Elem(), b.Elem())
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if skipField(a.Type().Field(i)) {
				continue
			}
			if !equal(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Slice:
		if a.Len() != b.Len() {
			return false
		}
		for i := 0; i < a.Len(); i++ {
			if !equal(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	default:
		return a.Interface() == b.Interface()
	}
}

// diffChildren are the differing node-valued children of a node pair, or
// own=true if a non-node field (an operator, a literal, a list length)
// differs.
func diffChildren(a, b reflect.Value) (diffs []pair, own bool) {
	av, bv := a.Elem(), b.Elem()
	for i := 0; i < av.NumField(); i++ {
		f := av.Type().Field(i)
		if skipField(f) {
			continue
		}
		x, y := av.Field(i), bv.Field(i)
		switch {
		case f.Type.Implements(nodeType):
			if !equal(x, y) {
				if x.IsNil() || y.IsNil() {
					return nil, true
				}
				diffs = append(diffs, pair{x.Interface().(ast.Node), y.Interface().(ast.Node)})
			}
		case f.Type.Kind() == reflect.Slice && f.Type.Elem().Implements(nodeType):
			if x.Len() != y.Len() {
				return nil, true
			}
			for j := 0; j < x.Len(); j++ {
				if !equal(x.Index(j), y.Index(j)) {
					diffs = append(diffs, pair{x.Index(j).Interface().(ast.Node), y.Index(j).Interface().(ast.Node)})
				}
			}
		default:
			if !equal(x, y) {
				return nil, true
			}
		}
	}
	return diffs, false
}

// sitePath is the path of node pairs from the files down to the deepest
// pair that holds every difference.
func sitePath(a, b ast.Node) []pair {
	path := []pair{{a, b}}
	for {
		av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
		if av.Type() != bv.Type() {
			return path
		}
		diffs, own := diffChildren(av, bv)
		if own || len(diffs) != 1 {
			return path
		}
		a, b = diffs[0].a, diffs[0].b
		path = append(path, pair{a, b})
	}
}

// --- choosing the switchable node ---

type site struct {
	n          int
	kind       string
	start, end int    // byte range in the original file that the switch replaces
	mutated    string // mutago's text for the switched part
	typ        string // expr: the closure's result type
	file       string
	climbed    int
	constCtx   bool
}

func printNode(fset *token.FileSet, n any) string {
	var buf bytes.Buffer
	_ = printer.Fprint(&buf, fset, n)
	return buf.String()
}

func printStmts(fset *token.FileSet, list []ast.Stmt) string {
	var parts []string
	for _, s := range list {
		parts = append(parts, printNode(fset, s))
	}
	return strings.Join(parts, "\n")
}

// typeName is t as source in file f of package pkg, or "" if it can't be
// named there (an unexported type of another package, a package the file
// doesn't import, an untyped type).
func typeName(t types.Type, f *ast.File, pkg string) string {
	imports := map[string]string{}
	for _, is := range f.Imports {
		p := strings.Trim(is.Path.Value, `"`)
		name := ""
		if is.Name != nil {
			name = is.Name.Name
		}
		imports[p] = name
	}
	ok := true
	s := types.TypeString(t, func(p *types.Package) string {
		if p.Path() == pkg {
			return ""
		}
		name, in := imports[p.Path()]
		if !in || name == "." || name == "_" {
			ok = false
			return p.Name()
		}
		if name != "" {
			return name
		}
		return p.Name()
	})
	seen := map[types.Type]bool{}
	var walk func(types.Type)
	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		switch t := t.(type) {
		case *types.Named:
			if t.Obj().Pkg() != nil && t.Obj().Pkg().Path() != pkg && !t.Obj().Exported() {
				ok = false
			}
			if ta := t.TypeArgs(); ta != nil {
				for i := 0; i < ta.Len(); i++ {
					walk(ta.At(i))
				}
			}
		case *types.Pointer:
			walk(t.Elem())
		case *types.Slice:
			walk(t.Elem())
		case *types.Array:
			walk(t.Elem())
		case *types.Map:
			walk(t.Key())
			walk(t.Elem())
		case *types.Chan:
			walk(t.Elem())
		case *types.Signature:
			walk(t.Params())
			walk(t.Results())
		case *types.Tuple:
			for i := 0; i < t.Len(); i++ {
				walk(t.At(i).Type())
			}
		case *types.Basic:
			if t.Info()&types.IsUntyped != 0 {
				ok = false
			}
		}
	}
	walk(t)
	if !ok {
		return ""
	}
	return s
}

func resultType(t types.Type, f *ast.File, pkg string) string {
	if tu, ok := t.(*types.Tuple); ok {
		var parts []string
		for i := 0; i < tu.Len(); i++ {
			s := typeName(tu.At(i).Type(), f, pkg)
			if s == "" {
				return ""
			}
			parts = append(parts, s)
		}
		return "(" + strings.Join(parts, ", ") + ")"
	}
	if b, ok := t.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
		if b.Kind() == types.UntypedNil {
			return ""
		}
		t = types.Default(t)
	}
	return typeName(t, f, pkg)
}

// exprAllowed says whether the expression a (child of parent) can be
// replaced by a call of a closure.
func exprAllowed(parent, a ast.Node) bool {
	switch p := parent.(type) {
	case *ast.AssignStmt:
		for _, l := range p.Lhs {
			if l == a {
				return false
			}
		}
	case *ast.IncDecStmt:
		return false
	case *ast.UnaryExpr:
		return p.Op != token.AND
	case *ast.RangeStmt:
		return a != p.Key && a != p.Value
	case *ast.SelectorExpr:
		return a != p.Sel
	case *ast.KeyValueExpr:
		return a != p.Key
	case *ast.CallExpr:
		return a != p.Fun
	case *ast.GoStmt, *ast.DeferStmt:
		return false
	case *ast.ValueSpec, *ast.Field, *ast.LabeledStmt, *ast.BranchStmt, *ast.TypeSpec:
		return false
	}
	return true
}

func hasRecover(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if _, ok := x.(*ast.FuncLit); ok {
			return false
		}
		if c, ok := x.(*ast.CallExpr); ok {
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "recover" {
				found = true
			}
		}
		return !found
	})
	return found
}

// constOrType: a const or type declaration, or a type expression, on
// path[0..i]: no run-time switch below it.
func constOrType(path []pair, i int) bool {
	for j := 0; j <= i; j++ {
		switch n := path[j].a.(type) {
		case *ast.GenDecl:
			if n.Tok == token.CONST || n.Tok == token.TYPE {
				return true
			}
		case *ast.ArrayType, *ast.FuncType, *ast.MapType, *ast.ChanType, *ast.StructType, *ast.InterfaceType:
			return true
		}
	}
	return false
}

func choose(m *Mutant, path []pair, afset, bfset *token.FileSet, af *ast.File, info *types.Info, pkg string) (*site, string) {
	off := func(p token.Pos) int { return afset.Position(p).Offset }
	s := &site{n: m.N, file: m.File}
	s.constCtx = constOrType(path, len(path)-1)
	for i := len(path) - 1; i >= 1; i-- {
		a, b, parent := path[i].a, path[i].b, path[i-1].a
		s.climbed = len(path) - 1 - i
		switch a := a.(type) {
		case ast.Expr:
			if constOrType(path, i) || !exprAllowed(parent, a) || hasRecover(a) {
				continue
			}
			tv, ok := info.Types[a]
			if !ok || !tv.IsValue() {
				continue
			}
			t := resultType(tv.Type, af, pkg)
			if t == "" {
				continue
			}
			s.kind, s.typ = "expr", t
			s.start, s.end = off(a.Pos()), off(a.End())
			s.mutated = printNode(bfset, b)
			return s, ""
		case *ast.BlockStmt:
			if constOrType(path, i) {
				continue
			}
			bb := b.(*ast.BlockStmt)
			s.kind = "block"
			s.start, s.end = off(a.Lbrace)+1, off(a.Rbrace)
			s.mutated = printStmts(bfset, bb.List)
			return s, ""
		case *ast.CaseClause:
			bc := b.(*ast.CaseClause)
			if !equal(reflect.ValueOf(a.List), reflect.ValueOf(bc.List)) {
				continue
			}
			s.kind = "clause"
			s.start, s.end = off(a.Colon)+1, off(a.End())
			s.mutated = printStmts(bfset, bc.Body)
			return s, ""
		case *ast.CommClause:
			bc := b.(*ast.CommClause)
			if !equal(reflect.ValueOf(a.Comm), reflect.ValueOf(bc.Comm)) {
				continue
			}
			s.kind = "clause"
			s.start, s.end = off(a.Colon)+1, off(a.End())
			s.mutated = printStmts(bfset, bc.Body)
			return s, ""
		case ast.Stmt:
			switch parent.(type) {
			case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			default:
				continue
			}
			if as, ok := a.(*ast.AssignStmt); ok && as.Tok == token.DEFINE {
				continue
			}
			if _, ok := a.(*ast.DeclStmt); ok {
				continue
			}
			if _, ok := a.(*ast.LabeledStmt); ok {
				continue
			}
			s.kind = "stmt"
			s.start, s.end = off(a.Pos()), off(a.End())
			s.mutated = printNode(bfset, b)
			return s, ""
		case *ast.FuncDecl, *ast.GenDecl, *ast.File:
			return nil, fmt.Sprintf("package level (%T)", a)
		}
	}
	return nil, "package level"
}

// --- rendering ---

type group struct {
	kind       string
	start, end int
	typ        string
	sites      []*site
}

func rank(kind string) int {
	if kind == "expr" {
		return 1
	}
	return 0
}

// render is src[a:b] with every group in groups (all inside [a,b), sorted
// by start asc, end desc, outer kind first) switched.
func render(src []byte, a, b int, groups []*group) string {
	var out strings.Builder
	pos := a
	for i := 0; i < len(groups); {
		g := groups[i]
		j := i + 1
		for j < len(groups) && groups[j].start >= g.start && groups[j].end <= g.end {
			j++
		}
		out.Write(src[pos:g.start])
		out.WriteString(wrap(g, render(src, g.start, g.end, groups[i+1:j])))
		pos = g.end
		i = j
	}
	out.Write(src[pos:b])
	return out.String()
}

func wrap(g *group, orig string) string {
	var w strings.Builder
	switch g.kind {
	case "expr":
		fmt.Fprintf(&w, "func() %s {\nswitch toddMutant {\n", g.typ)
		for _, s := range g.sites {
			fmt.Fprintf(&w, "case %d:\nreturn %s\n", s.n, s.mutated)
		}
		fmt.Fprintf(&w, "}\nreturn %s\n}()", orig)
	default:
		if g.kind != "stmt" {
			w.WriteString("\n")
		}
		for i, s := range g.sites {
			if i > 0 {
				w.WriteString(" else ")
			}
			fmt.Fprintf(&w, "if toddMutant == %d {\n%s\n}", s.n, s.mutated)
		}
		fmt.Fprintf(&w, " else {\n%s\n}", orig)
		if g.kind != "stmt" {
			w.WriteString("\n")
		}
	}
	return w.String()
}

func groupsOf(sites []*site) []*group {
	byKey := map[[3]any]*group{}
	var gs []*group
	for _, s := range sites {
		k := [3]any{s.kind, s.start, s.end}
		g, ok := byKey[k]
		if !ok {
			g = &group{kind: s.kind, start: s.start, end: s.end, typ: s.typ}
			byKey[k] = g
			gs = append(gs, g)
		}
		g.sites = append(g.sites, s)
	}
	sort.Slice(gs, func(i, j int) bool {
		if gs[i].start != gs[j].start {
			return gs[i].start < gs[j].start
		}
		if gs[i].end != gs[j].end {
			return gs[i].end > gs[j].end
		}
		return rank(gs[i].kind) < rank(gs[j].kind)
	})
	return gs
}

const genFile = "zz_toddmutant.go"

func genSrc(pkgName string) []byte {
	return []byte("package " + pkgName + "\n\nimport (\n\t\"os\"\n\t\"strconv\"\n)\n\n// toddMutant is the mutant this run switches on (0: none).\nvar toddMutant = func() int {\n\tn, _ := strconv.Atoi(os.Getenv(\"TODD_MUTANT\"))\n\treturn n\n}()\n")
}

// instrumented are the files of sites rendered.
func instrumented(pi *pkgInfo, sites []*site) map[string][]byte {
	byFile := map[string][]*site{}
	for _, s := range sites {
		byFile[s.file] = append(byFile[s.file], s)
	}
	out := map[string][]byte{}
	for f, ss := range byFile {
		src := pi.src[f]
		out[f] = []byte(render(src, 0, len(src), groupsOf(ss)))
	}
	return out
}

func parallel(n, workers int, f func(i int)) {
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				f(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		next <- i
	}
	close(next)
	wg.Wait()
}

func cmdPlan(root, pkg, listing, outDir string, workers int) error {
	pi, err := goList(root, pkg)
	if err != nil {
		return err
	}
	if err0, _, _, _ := pi.check(nil, nil); err0 != nil {
		return fmt.Errorf("the package does not type-check unmutated: %v", err0)
	}
	b, err := os.ReadFile(listing)
	if err != nil {
		return err
	}
	var rep struct{ Killed []listEntry }
	if err := json.Unmarshal(b, &rep); err != nil {
		return err
	}
	ms := make([]*Mutant, len(rep.Killed))
	mutSrc := make([][]byte, len(rep.Killed))
	for i, e := range rep.Killed {
		file := filepath.Base(e.Mutator.OriginalFilePath)
		ms[i] = &Mutant{N: i + 1, ID: e.ID, Mutator: e.Mutator.MutatorName, File: file, Line: e.Mutator.OriginalStartLine}
		src, ok := pi.src[file]
		if !ok || filepath.Dir(e.Mutator.OriginalFilePath) != pkg {
			return fmt.Errorf("mutant %s in %s: not a production file of %s", e.ID, e.Mutator.OriginalFilePath, pkg)
		}
		mutated, err := applyDiff(string(src), e.Diff)
		if err != nil {
			return fmt.Errorf("mutant %s: %v", e.ID, err)
		}
		mutSrc[i] = []byte(mutated)
	}
	// 1. each mutant alone: does it type-check (mutago: skipped if not)?
	parallel(len(ms), workers, func(i int) {
		if err, _, _, _ := pi.check(map[string][]byte{ms[i].File: mutSrc[i]}, nil); err != nil {
			ms[i].Status, ms[i].Reason = "skipped", err.Error()
		}
	})
	// 2. the site of each, in the original's AST with types
	_, ofset, ofiles, info := pi.check(nil, nil)
	gen := map[string][]byte{genFile: genSrc(ofiles[pi.prod[0]].Name.Name)}
	sites := make([]*site, len(ms))
	for i, m := range ms {
		if m.Status == "skipped" {
			continue
		}
		bfset := token.NewFileSet()
		bf, err := parser.ParseFile(bfset, m.File, mutSrc[i], parser.ParseComments)
		if err != nil {
			m.Status, m.Reason = "skipped", err.Error()
			continue
		}
		path := sitePath(ofiles[m.File], bf)
		m.SiteNode = fmt.Sprintf("%T", path[len(path)-1].a)
		if len(path) == 1 {
			m.Status, m.Reason = "fallback", "no difference found"
			continue
		}
		s, why := choose(m, path, ofset, bfset, ofiles[m.File], info, pi.importPath)
		if s == nil {
			m.Status, m.Reason, m.ConstCtx = "fallback", why, constOrType(path, len(path)-1)
			continue
		}
		m.Kind, m.Climbed, m.ConstCtx = s.kind, s.climbed, s.constCtx
		sites[i] = s
	}
	// 3. each site switched alone must type-check
	parallel(len(ms), workers, func(i int) {
		if sites[i] == nil {
			return
		}
		if err, _, _, _ := pi.check(instrumented(pi, []*site{sites[i]}), gen); err != nil {
			ms[i].Status, ms[i].Reason = "fallback", "switch does not type-check: "+err.Error()
			sites[i] = nil
		}
	})
	// 4. all switched sites together
	var keep []*site
	for i, s := range sites {
		if s != nil {
			keep = append(keep, s)
			ms[i].Status = "schemata"
		}
	}
	files := instrumented(pi, keep)
	if err, _, _, _ := pi.check(files, gen); err != nil {
		return fmt.Errorf("the schemata package does not type-check: %v", err)
	}
	// 5. write the overlays
	if err := os.MkdirAll(filepath.Join(outDir, "schemata"), 0o755); err != nil {
		return err
	}
	replace := map[string]string{}
	for f, b := range files {
		p := filepath.Join(outDir, "schemata", f)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
		replace[filepath.Join(pi.dir, f)] = p
	}
	p := filepath.Join(outDir, "schemata", genFile)
	if err := os.WriteFile(p, gen[genFile], 0o644); err != nil {
		return err
	}
	replace[filepath.Join(pi.dir, genFile)] = p
	if err := writeOverlay(filepath.Join(outDir, "schemata.json"), replace); err != nil {
		return err
	}
	for i, m := range ms {
		if m.Status != "fallback" {
			continue
		}
		d := filepath.Join(outDir, "fallback", fmt.Sprint(m.N))
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
		p := filepath.Join(d, m.File)
		if err := os.WriteFile(p, mutSrc[i], 0o644); err != nil {
			return err
		}
		m.Overlay = filepath.Join(d, "overlay.json")
		if err := writeOverlay(m.Overlay, map[string]string{filepath.Join(pi.dir, m.File): p}); err != nil {
			return err
		}
	}
	out, _ := json.MarshalIndent(ms, "", " ")
	return os.WriteFile(filepath.Join(outDir, "plan.json"), out, 0o644)
}

func writeOverlay(path string, replace map[string]string) error {
	b, _ := json.Marshal(map[string]any{"Replace": replace})
	return os.WriteFile(path, b, 0o644)
}

// applyDiff is todd's judge.ApplyDiff (internal/judge/judge.go), copied.
func applyDiff(src, diff string) (string, error) {
	lines := strings.SplitAfter(src, "\n")
	var out []string
	next, inHunk := 0, false
	for _, d := range strings.SplitAfter(diff, "\n") {
		switch {
		case strings.HasPrefix(d, "@@ "):
			var from int
			if _, err := fmt.Sscanf(strings.Fields(d)[1], "-%d", &from); err != nil {
				return "", fmt.Errorf("hunk header %q", d)
			}
			start := max(from-1, 0)
			if start < next || start > len(lines) {
				return "", fmt.Errorf("hunk out of place: %q", d)
			}
			out = append(out, lines[next:start]...)
			next, inHunk = start, true
		case !inHunk || d == "":
		case d[0] == '+':
			out = append(out, d[1:])
		case d[0] == ' ' || d[0] == '-':
			if next >= len(lines) || lines[next] != d[1:] {
				return "", fmt.Errorf("line %d does not match the diff", next+1)
			}
			if d[0] == ' ' {
				out = append(out, lines[next])
			}
			next++
		default:
			return "", fmt.Errorf("unsupported diff line %q", d)
		}
	}
	return strings.Join(append(out, lines[next:]...), ""), nil
}
