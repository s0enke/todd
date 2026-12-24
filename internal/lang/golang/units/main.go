// Command units runs each top-level test of the module alone with coverage
// and prints, as JSON, the code each one ran (#118), and the files packages
// embed (copies of them may run where coverage cannot see). Binaries the
// tests build count too: GOFLAGS=-cover reaches their go build, GOCOVERDIR
// the binary.
// todd embeds it and runs it in a shadow copy from the module root:
//
//	go run ./.todd-units/main.go <test timeout>
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

type block struct {
	File     string
	From, To int
	Child    bool `json:",omitempty"` // a child process of the test ran it (#1740)
}

type unit struct {
	Package, Test string
	Ran           []block
	Failed        bool          // failed under coverage: may have run other code without it
	Elapsed       time.Duration // its test binary's run, built before (#396)
	CPU           time.Duration // that run's CPU time, user + sys, from its process state (#1439)
	dir, binary   string
	sets          []string // its data sets: direct subtests that ran
	gone          bool     // no test of its name ran: a listed data set no test has any more
	limit         string   // its own test timeout, if todd gave it one (#1458)
	Output        []string `json:",omitempty"` // what it printed, if it failed (#802)
}

// cut says whether u's own limit stopped it: it failed and ran as long as the
// limit (#1458).
func (u *unit) cut() bool {
	limit, err := time.ParseDuration(u.limit)
	return err == nil && u.Failed && u.Elapsed >= limit
}

func main() {
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(timeout string) error {
	tmp, err := os.MkdirTemp("", "todd-units-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	out, err := exec.Command("go", "list", "-json", "./...").Output()
	if err != nil {
		return fmt.Errorf("go list: %w", err)
	}
	// Only these tests and data sets, by package, if todd lists them (#145);
	// a package listed with test "" runs whole. One listed with a limit stops
	// at it, not at timeout (#1458).
	var only map[string][]string
	limits := map[[2]string]string{} // package and test -> limit
	if b, err := os.ReadFile(".todd-units/only.json"); err == nil {
		var names []struct{ Package, Test, Limit string }
		if err := json.Unmarshal(b, &names); err != nil {
			return fmt.Errorf("only.json: %w", err)
		}
		only = map[string][]string{}
		for _, n := range names {
			only[n.Package] = append(only[n.Package], n.Test)
			limits[[2]string{n.Package, n.Test}] = n.Limit
		}
	}
	dirs := map[string]string{} // import path -> dir relative to root
	var units, listed []*unit   // listed: data sets todd named
	var embedded []string
	dec := json.NewDecoder(bytes.NewReader(out))
	for i := 0; dec.More(); i++ {
		var p struct {
			ImportPath, Dir                       string
			EmbedFiles, TestGoFiles, XTestGoFiles []string
		}
		if err := dec.Decode(&p); err != nil {
			return fmt.Errorf("go list: %w", err)
		}
		rel, err := filepath.Rel(root, p.Dir)
		if err != nil {
			return err
		}
		dirs[p.ImportPath] = filepath.ToSlash(rel)
		for _, f := range p.EmbedFiles {
			embedded = append(embedded, path.Join(filepath.ToSlash(rel), f))
		}
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 || only != nil && only[p.ImportPath] == nil {
			continue
		}
		binary := filepath.Join(tmp, strconv.Itoa(i)+".test")
		if err := build(p.Dir, slices.Concat(p.TestGoFiles, p.XTestGoFiles), binary, p.ImportPath); err != nil {
			return err
		}
		list := exec.Command(binary, "-test.list", ".")
		list.Dir = p.Dir
		names, err := list.Output()
		if err != nil {
			return fmt.Errorf("%s -test.list: %w", p.ImportPath, err)
		}
		for _, name := range strings.Fields(string(names)) {
			if only == nil || slices.Contains(only[p.ImportPath], name) || slices.Contains(only[p.ImportPath], "") {
				units = append(units, &unit{Package: p.ImportPath, Test: name, dir: p.Dir, binary: binary, limit: limits[[2]string{p.ImportPath, name}]})
			}
		}
		for _, name := range only[p.ImportPath] {
			if strings.Contains(name, "/") {
				listed = append(listed, &unit{Package: p.ImportPath, Test: name, dir: p.Dir, binary: binary, limit: limits[[2]string{p.ImportPath, name}]})
			}
		}
	}

	if err := runAll(units, filepath.Join(tmp, "u"), timeout, dirs); err != nil {
		return err
	}
	// A test with data sets (direct subtests) is its data sets, each run
	// alone (#156). They run the test's own code too: parents run.
	sets, all := slices.Clone(listed), slices.Clone(listed)
	for _, u := range units {
		if len(u.sets) == 0 || u.cut() { // cut: the sets behind the cut never started, so it stays whole (#1458)
			all = append(all, u)
			continue
		}
		for _, name := range u.sets {
			s := &unit{Package: u.Package, Test: name, dir: u.dir, binary: u.binary, limit: u.limit}
			sets = append(sets, s)
			all = append(all, s)
		}
	}
	if err := runAll(sets, filepath.Join(tmp, "s"), timeout, dirs); err != nil {
		return err
	}
	all = slices.DeleteFunc(all, func(u *unit) bool { return u.gone }) // no result, as in a run of the named tests
	return json.NewEncoder(os.Stdout).Encode(struct {
		Units    []*unit
		Unseen   []string
		Packages map[string]string
	}{all, embedded, dirs})
}

// build builds the test binary of pkg with its test files as code
// (asCodeDir), so the coverage shows their lines too (#224), and puts them
// back right after. Where that does not build (an external test that imports
// its own package, ...), it builds them as they are.
func build(dir string, tests []string, binary, pkg string) error {
	compile := func() ([]byte, error) {
		return exec.Command("go", "test", "-c", "-cover", "-coverpkg=./...", "-o", binary, pkg).CombinedOutput()
	}
	restore, err := asCodeDir(dir, tests)
	if err == nil {
		_, err = compile()
	}
	if err == nil {
		_, err = os.Stat(binary) // test files without tests become code: no test files, go test -c writes nothing
	}
	if errors.Join(err, restore()) == nil {
		return nil
	}
	if b, err := compile(); err != nil {
		return fmt.Errorf("go test -c %s: %w\n%s", pkg, err, b)
	}
	return nil
}

// runAll runs units, each alone and at most one per CPU at a time, with the
// counters of unit i in dir<i>.
func runAll(units []*unit, dir, timeout string, dirs map[string]string) error {
	errs := make([]error, len(units))
	slots := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, u := range units {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			errs[i] = ran(u, dir+strconv.Itoa(i), timeout, dirs)
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

// runPattern is a -test.run pattern for exactly the test named name: Go
// matches the pattern's parts, split at "/", against the name's levels.
func runPattern(name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		parts[i] = "^" + regexp.QuoteMeta(p) + "$"
	}
	return strings.Join(parts, "/")
}

// direct are the direct subtests of parent among the tests named: a name
// with "/" in it, t.Run("a/b"), is one level unless parent/a ran too.
func direct(parent string, names map[string]bool) []string {
	var out []string
	for name := range names {
		rest, ok := strings.CutPrefix(name, parent+"/")
		if !ok {
			continue
		}
		nested := false
		for i, c := range rest {
			if c == '/' && names[parent+"/"+rest[:i]] {
				nested = true
				break
			}
		}
		if !nested {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// coverEnv is the environment of a unit that writes its counters to dir:
// the inherited one, with -cover added to GOFLAGS.
func coverEnv(dir string) []string {
	return append(os.Environ(), "GOFLAGS="+os.Getenv("GOFLAGS")+" -cover", "GOCOVERDIR="+dir)
}

// ran runs one unit with its counters in dir and sets the blocks it ran,
// how long it ran and its data sets. A unit that fails here is marked
// Failed: coverage may have changed what it ran.
func ran(u *unit, dir, timeout string, dirs map[string]string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	child, _ := os.MkdirTemp(dir, "child-") // its child processes' counters (#1740); no folder: blocks says so
	if u.limit != "" {
		timeout = u.limit
	}
	var out bytes.Buffer
	test := exec.Command(u.binary, "-test.v=test2json", "-test.count=1", "-test.run="+runPattern(u.Test),
		"-test.timeout="+timeout, "-test.gocoverdir="+dir, "-test.paniconexit0") // os.Exit(0) in a test fails it, as under go test (#1790)
	test.Dir = u.dir
	test.Env = coverEnv(child)
	test.Stdout, test.Stderr = &out, &out // one stream, as go test's: a timeout's goroutines go to stderr (#1458)
	test.WaitDelay = time.Second          // a process it left behind may hold the stream open
	start := time.Now()
	u.Failed = test.Run() != nil
	u.Elapsed = time.Since(start)
	if ps := test.ProcessState; ps != nil {
		u.CPU = ps.UserTime() + ps.SystemTime()
	}
	conv := exec.Command("go", "tool", "test2json")
	conv.Stdin = &out
	events, err := conv.Output()
	if err != nil {
		return fmt.Errorf("test2json %s %s: %w", u.Package, u.Test, err)
	}
	names := map[string]bool{}
	dec := json.NewDecoder(bytes.NewReader(events))
	for dec.More() {
		var e struct{ Action, Test, Output string }
		if err := dec.Decode(&e); err != nil {
			return fmt.Errorf("test2json %s %s: %w", u.Package, u.Test, err)
		}
		if u.Failed && e.Action == "output" {
			u.Output = append(u.Output, strings.TrimSuffix(e.Output, "\n"))
		}
		if e.Action == "run" {
			names[e.Test] = true
		}
	}
	u.sets = direct(u.Test, names)
	u.gone = !names[u.Test]
	byTest, testErr := blocks(u, dir, dirs)
	byChild, childErr := blocks(u, child, dirs)
	u.Ran = merged(byTest, byChild)
	return errors.Join(testErr, childErr)
}

// merged are the blocks a test ran, each once: Child is set on what a child
// process ran, also if the test process ran it too (#1740).
func merged(byTest, byChild []block) []block {
	var ran []block
	for _, b := range byTest {
		if !slices.Contains(byChild, b) {
			ran = append(ran, b)
		}
	}
	for _, b := range byChild {
		b.Child = true
		ran = append(ran, b)
	}
	return ran
}

// blocks reads the counters in dir: the blocks unit u ran. An empty dir, as
// the children's of a test that starts none, needs no covdata run.
func blocks(u *unit, dir string, dirs map[string]string) ([]block, error) {
	if files, err := os.ReadDir(dir); len(files) == 0 {
		return nil, err
	}
	profile := dir + ".txt"
	if b, err := exec.Command("go", "tool", "covdata", "textfmt", "-i="+dir, "-o="+profile).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("covdata %s %s: %w\n%s", u.Package, u.Test, err, b)
	}
	f, err := os.Open(profile)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var blocks []block
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		// Profile line: import/path/file.go:fromLine.col,toLine.col stmts count
		var file string
		var from, fromCol, to, toCol, stmts, count int
		line := sc.Text()
		colon := strings.LastIndex(line, ":")
		if strings.HasPrefix(line, "mode:") || colon < 0 {
			continue
		}
		file = line[:colon]
		if _, err := fmt.Sscanf(line[colon+1:], "%d.%d,%d.%d %d %d", &from, &fromCol, &to, &toCol, &stmts, &count); err != nil {
			return nil, fmt.Errorf("profile line %q: %w", line, err)
		}
		pkg, ok := dirs[path.Dir(file)]
		if count == 0 || !ok {
			continue
		}
		name := path.Base(file)
		if test, ok := strings.CutSuffix(name, "_test_todd.go"); ok { // a test file as code (asCodeDir)
			name = test + "_test.go"
		}
		blocks = append(blocks, block{File: path.Join(pkg, name), From: from, To: to})
	}
	return blocks, sc.Err()
}

// asCode is a test file as code coverage instruments (#224): one package
// (the _test suffix gone), every test renamed cov<Name> and called from a
// wrapper, every line where it was. A file under a build constraint or with
// examples keeps its tests: a wrapper could call a test that is not built,
// and examples run only from test files.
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
	for _, e := range slices.Backward(edits) { // from the end: offsets before an edit stay valid
		out = slices.Concat(out[:e.at], []byte(e.new), out[e.at+len(e.old):])
	}
	return out, wrappers, keep, nil
}

// asCodeDir puts the test files of the package in dir (as go list names
// them) in place as code: x_test.go becomes x_test_todd.go unless asCode
// keeps it, the wrappers go to zz_todd_test.go. restore puts every file
// back as it was.
func asCodeDir(dir string, tests []string) (restore func() error, err error) {
	originals := map[string][]byte{}
	var created, wrappers []string
	restore = func() error {
		var errs []error
		for _, name := range created {
			errs = append(errs, os.Remove(filepath.Join(dir, name)))
		}
		for name, src := range originals {
			errs = append(errs, os.WriteFile(filepath.Join(dir, name), src, 0o644))
		}
		return errors.Join(errs...)
	}
	var errs []error
	var pkg []byte
	for _, name := range tests {
		src, _ := os.ReadFile(filepath.Join(dir, name)) // unreadable: it does not parse either
		out, ws, keep, err := asCode(src)
		if err != nil {
			return restore, fmt.Errorf("%s: %w", name, err)
		}
		originals[name] = src
		to := name
		if !keep {
			to = strings.TrimSuffix(name, ".go") + "_todd.go"
			created = append(created, to)
			errs = append(errs, os.Remove(filepath.Join(dir, name)))
		}
		errs = append(errs, os.WriteFile(filepath.Join(dir, to), out, 0o644))
		wrappers = append(wrappers, ws...)
		f, _ := parser.ParseFile(token.NewFileSet(), "", out, parser.PackageClauseOnly) // asCode parsed it
		pkg = []byte(f.Name.Name)
	}
	if len(wrappers) > 0 {
		created = append(created, "zz_todd_test.go")
		src := "package " + string(pkg) + "\n\nimport \"testing\"\n\n" + strings.Join(wrappers, "\n") + "\n"
		errs = append(errs, os.WriteFile(filepath.Join(dir, "zz_todd_test.go"), []byte(src), 0o644))
	}
	return restore, errors.Join(errs...)
}

// isTest: name has one of the prefixes by go test's rule: then nothing or
// no lower-case letter.
func isTest(name string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		rest, ok := strings.CutPrefix(name, prefix)
		if ok && (rest == "" || !unicode.IsLower([]rune(rest)[0])) {
			return true
		}
	}
	return false
}
