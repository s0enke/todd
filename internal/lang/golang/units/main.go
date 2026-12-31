// Command units runs each top-level test of the module alone with coverage
// and prints, as JSON, the code each one ran (#118), and the files packages
// embed (copies of them may run where coverage cannot see). Binaries the
// tests build count too: GOFLAGS=-cover reaches their go build, GOCOVERDIR
// the binary.
// todd embeds it and runs it in a shadow copy from the module root:
//
//	go run ./.todd-units/main.go <test timeout>
//
// The standard input is the list of the tests and data sets to run,
// [{"Package", "Test"}], or null for every test. An input that does not
// decode ends it with exit code 1 and the problem on stderr (#1808).
//
// If .todd-units/unseen is there, todd has not run this tree: a package that
// does not build, needed by a test or not, is then the whole answer,
// {"NoBuild": "<package>"} (#2059).
//
// The pass-one helper asks it two more things, answered as JSON (#2068):
//
//	units log <dir>  how to build test binaries that log what they read, with
//	                 the swapped file in dir
//	units reads      for each {"Logs", "Dir", "Root"} on the standard input:
//	                 what the logs in the folder Logs of a run in Dir say was
//	                 read of the module at Root
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io"
	"maps"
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
	Output        []string `json:",omitempty"` // what it printed, if it failed (#802)
	Outside       bool     `json:",omitempty"` // it failed, and no test of it did: a crash, or an exit in a test (#2096)
	Read          *reads   `json:",omitempty"` // the files of the module it read (#1528); nil: no record (#2054)
	root          string   // the module's
	embeds        []string // the files its package's test files embed: no log shows them
	logs          bool     // its binary logs what it reads (#2054)
}

func main() {
	if err := asked(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// asked does what the arguments ask for: a run of the units, or one of pass
// one's questions (#2068), answered to out.
func asked(args []string, out io.Writer) error {
	switch args[0] {
	case "log":
		b := logging(args[1])
		var env []string
		if b.env != nil {
			env = b.env[len(os.Environ()):]
		}
		return json.NewEncoder(out).Encode(struct {
			Command  string
			Env      []string // on top of this process's
			Overlay  map[string]string
			LostExit string
		}{b.command, env, b.overlay, lostExit})
	case "reads":
		return answers(os.Stdin, out)
	}
	return run(args[0])
}

// answers says to out, for each question in in, what the logs of a run read,
// until in ends (#2068): pass one asks about more than a thousand runs of a
// package, too many to start this program for each.
func answers(in io.Reader, out io.Writer) error {
	questions, to := json.NewDecoder(in), json.NewEncoder(out)
	for {
		var q struct{ Logs, Dir, Root string }
		if err := questions.Decode(&q); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		if err := to.Encode(logged(&unit{logs: true, dir: q.Dir, root: q.Root}, q.Logs)); err != nil {
			return err
		}
	}
}

func run(timeout string) error {
	// Only these tests and data sets, by package, if todd lists them (#145);
	// a package listed with test "" runs whole. null is every test.
	b, _ := io.ReadAll(os.Stdin) // an input that is cut short does not decode
	var names []struct{ Package, Test string }
	if err := json.Unmarshal(b, &names); err != nil {
		return fmt.Errorf("units: the tests to run on stdin: %w", err)
	}
	var only map[string][]string
	if names != nil {
		only = map[string][]string{}
	}
	for _, n := range names {
		only[n.Package] = append(only[n.Package], n.Test)
	}
	tmp, err := os.MkdirTemp("", "todd-units-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err := os.Stat(".todd-units/unseen"); err == nil { // todd has not run this tree (#2059)
		broken, err := buildsNot()
		if err != nil {
			return err
		}
		if broken != "" {
			return json.NewEncoder(os.Stdout).Encode(struct{ NoBuild string }{broken})
		}
	}
	out, err := exec.Command("go", "list", "-json", "./...").Output()
	if err != nil {
		return fmt.Errorf("go list: %w", err)
	}
	dirs := map[string]string{} // import path -> dir relative to root
	var units, listed []*unit   // listed: data sets todd named
	var embedded []string
	var pkgs []testPackage
	var embedding []string // the packages whose test files embed, once for each pattern
	var embedders []string // every package that embeds, its test files too (#1528)
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p struct {
			ImportPath, Dir                                      string
			EmbedFiles, TestGoFiles, XTestGoFiles                []string
			EmbedPatterns, TestEmbedPatterns, XTestEmbedPatterns []string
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
		if len(p.EmbedPatterns)+len(p.TestEmbedPatterns)+len(p.XTestEmbedPatterns) > 0 {
			embedders = append(embedders, p.ImportPath)
		}
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 || only != nil && only[p.ImportPath] == nil {
			continue
		}
		for range slices.Concat(p.TestEmbedPatterns, p.XTestEmbedPatterns) {
			embedding = append(embedding, p.ImportPath)
		}
		pkgs = append(pkgs, testPackage{path: p.ImportPath, dir: p.Dir, tests: slices.Concat(p.TestGoFiles, p.XTestGoFiles),
			binary: filepath.Join(tmp, strconv.Itoa(len(dirs))+".test")})
	}
	embeds, err := testEmbeds(embedding, dirs)
	if err != nil {
		return err
	}
	for i, p := range pkgs {
		pkgs[i].embeds = embeds[p.path]
	}
	start := time.Now()
	if err := buildAll(pkgs, tmp); err != nil {
		return err
	}
	var took times
	for _, p := range pkgs {
		list := exec.Command(p.binary, "-test.list", ".")
		list.Dir = p.dir
		listing := time.Now()
		names, err := list.Output()
		if err != nil {
			return fmt.Errorf("%s -test.list: %w", p.path, err)
		}
		took.Packages = append(took.Packages, packageTimes{p.path, p.built, time.Since(listing)})
		for _, name := range strings.Fields(string(names)) {
			if only == nil || slices.Contains(only[p.path], name) || slices.Contains(only[p.path], "") {
				units = append(units, &unit{Package: p.path, Test: name, dir: p.dir, binary: p.binary, root: root, embeds: p.embeds, logs: p.logs})
			}
		}
		for _, name := range only[p.path] {
			if strings.Contains(name, "/") {
				listed = append(listed, &unit{Package: p.path, Test: name, dir: p.dir, binary: p.binary, root: root, embeds: p.embeds, logs: p.logs})
			}
		}
	}
	built := time.Now()
	took.Build = built.Sub(start)

	if err := runAll(units, filepath.Join(tmp, "u"), timeout, dirs); err != nil {
		return err
	}
	tested := time.Now()
	took.Tests = tested.Sub(built)
	// A test with data sets (direct subtests) is its data sets, each run
	// alone (#156). They run the test's own code too: parents run.
	sets, all := slices.Clone(listed), slices.Clone(listed)
	for _, u := range units {
		if len(u.sets) == 0 {
			all = append(all, u)
			continue
		}
		for _, name := range u.sets {
			s := &unit{Package: u.Package, Test: name, dir: u.dir, binary: u.binary, root: u.root, embeds: u.embeds, logs: u.logs}
			sets = append(sets, s)
			all = append(all, s)
		}
	}
	if err := runAll(sets, filepath.Join(tmp, "s"), timeout, dirs); err != nil {
		return err
	}
	took.Sets = time.Since(tested)
	all = slices.DeleteFunc(all, func(u *unit) bool { return u.gone }) // no result, as in a run of the named tests
	return json.NewEncoder(os.Stdout).Encode(struct {
		Units     []*unit
		Unseen    []string
		Embedding []string
		Packages  map[string]string
		Times     times
	}{all, embedded, embedders, dirs, took})
}

// buildsNot is a package of the module that does not build, as go test names
// its failed build (for a missing module the import that has none); "" if all
// build (#2059). It builds what a plain run does, packages without tests and
// the vet of each included, so both give the same result, and runs no test
// binary (-exec true). A go test that fails and names no build is an error:
// it did not tell. It fails so too if the module has no package, where
// nothing is to build.
func buildsNot() (string, error) {
	test := exec.Command("go", "test", "-json", "-run", "^$", "-exec", "true", "./...")
	var why bytes.Buffer
	test.Stderr = &why
	out, err := test.Output()
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var ev struct{ FailedBuild string }
		if derr := dec.Decode(&ev); derr != nil {
			err = errors.Join(err, derr)
			break
		}
		if ev.FailedBuild != "" {
			return ev.FailedBuild, nil
		}
	}
	if err != nil {
		if pkgs, lerr := exec.Command("go", "list", "-e", "./...").Output(); lerr == nil && len(pkgs) == 0 {
			return "", nil
		}
		return "", fmt.Errorf("go test of no test: %w\n%s", err, &why)
	}
	return "", nil
}

// times is where a run's time went, by phase (#1511): the builds and lists
// of the test binaries, the tests, the data sets.
type times struct {
	Build, Tests, Sets time.Duration
	Packages           []packageTimes
}

// packageTimes are the wall times of one package's build and -test.list.
// Builds of several packages run side by side: their sum can be more than the
// phase.
type packageTimes struct {
	Package     string
	Build, List time.Duration
}

// testPackage is a package with test files.
type testPackage struct {
	path, dir string
	tests     []string      // its test files, as go list names them
	binary    string        // where its test binary goes
	built     time.Duration // how long its build took; buildAll sets it
	embeds    []string      // the files its test files embed, from the module root
	logs      bool          // its test binary logs what it reads (#2054); buildAll sets it
}

// testEmbeds are the files, from the module root, that the test files of the
// packages named embed, by import path; dirs is import path -> dir. go list
// tells them only with -test (#1528).
func testEmbeds(named []string, dirs map[string]string) (map[string][]string, error) {
	files := map[string][]string{}
	if len(named) == 0 {
		return files, nil
	}
	list := exec.Command("go", append([]string{"list", "-test", "-json=ImportPath,TestEmbedFiles,XTestEmbedFiles"}, named...)...)
	var why bytes.Buffer
	list.Stderr = &why
	out, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("go list -test: %w\n%s", err, &why)
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p struct {
			ImportPath                      string
			TestEmbedFiles, XTestEmbedFiles []string
		}
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("go list -test: %w", err)
		}
		if dir, ok := dirs[p.ImportPath]; ok { // else a test variant
			for _, f := range slices.Concat(p.TestEmbedFiles, p.XTestEmbedFiles) {
				files[p.ImportPath] = append(files[p.ImportPath], path.Join(dir, f))
			}
		}
	}
	return files, nil
}

// knownLog is the SHA-256 of the internal/testlog/log.go that swappedLog
// stands in for: the file of Go 1.24 to 1.28rc1 (#2054).
const knownLog = "116a76747970a636a8888c7419486a3466385145a229cc5db7ca0b9ac7272348"

// swappedLog is Go's internal/testlog/log.go, and also writes what the
// process opens, lists, asks for by stat and changes its folder to, from its
// start to its end, to a file of its own, $TODD_READS.<pid> (#2054). Go's own
// log starts only with the tests.
const swappedLog = `package testlog

import (
	"sync/atomic"
	"syscall"
)

type Interface interface {
	Getenv(key string)
	Stat(file string)
	Open(file string)
	Chdir(dir string)
}

var logger atomic.Pointer[Interface]

func SetLogger(impl Interface) {
	if !logger.CompareAndSwap(nil, &impl) {
		panic("testlog: SetLogger must be called only once")
	}
}

func Logger() Interface {
	var impl Interface
	if p := logger.Load(); p != nil {
		impl = *p
	}
	if to == "" {
		return impl
	}
	return both{impl}
}

func Getenv(name string) {
	if log := Logger(); log != nil {
		log.Getenv(name)
	}
}

func Open(name string) {
	if log := Logger(); log != nil {
		log.Open(name)
	}
}

func Stat(name string) {
	if log := Logger(); log != nil {
		log.Stat(name)
	}
}

// both records a call and passes it on to Go's logger, if there is one.
type both struct{ next Interface }

func (b both) Getenv(key string) {
	if b.next != nil {
		b.next.Getenv(key)
	}
}

func (b both) Stat(file string) {
	record("stat", file)
	if b.next != nil {
		b.next.Stat(file)
	}
}

func (b both) Open(file string) {
	record("open", file)
	if b.next != nil {
		b.next.Open(file)
	}
}

func (b both) Chdir(dir string) {
	record("chdir", dir)
	if b.next != nil {
		b.next.Chdir(dir)
	}
}

// to is the log of this process; "" if todd asked for none: it does for the
// coverage map and for the mutant runs of pass one (#2068). The file is
// opened for each line: a test may close every descriptor it finds.
var to = start()

func start() string {
	prefix, ok := syscall.Getenv("TODD_READS")
	if !ok {
		return ""
	}
	digits := ""
	for pid := syscall.Getpid(); pid > 0; pid /= 10 {
		digits = string(rune('0'+pid%10)) + digits
	}
	to := prefix + "." + digits
	line(to, "")
	return to
}

func record(op, name string) {
	if to == "" || name == "" {
		return
	}
	for _, c := range []byte(name) {
		if c == '\n' {
			line(to, "newline \n") // an op the reader does not know: reads everything
			return
		}
	}
	if name[0] != '/' {
		dir, err := syscall.Getwd()
		if err != nil {
			line(to, "nowd \n")
			return
		}
		name = dir + "/" + name
	}
	line(to, op+" "+name+"\n")
}

// line appends s to the log. If it can't, a dir beside it says so (a dir
// needs no descriptor); if that fails too, the process ends.
func line(to, s string) {
	fd, err := syscall.Open(to, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_APPEND|syscall.O_CLOEXEC, 0o666)
	if err == nil {
		n := len(s)
		if s != "" {
			n, err = syscall.Write(fd, []byte(s))
		}
		_ = syscall.Close(fd)
		if err == nil && n == len(s) {
			return
		}
	}
	if err := syscall.Mkdir(to+".lost", 0o777); err != nil && err != syscall.EEXIST {
		_, _ = syscall.Write(2, []byte("todd: can't record what this test reads\n"))
		syscall.Exit(` + lostExit + `)
	}
}
`

// lostExit is the exit code of a process that can't write down what it reads.
const lostExit = "87"

// builder is how the test binaries build.
type builder struct {
	command string            // the go command
	env     []string          // its environment; nil: this process's
	overlay map[string]string // the swap of log.go (#2054); nil: none, the binaries log nothing
}

// logging is the builder of test binaries that log what they read
// (swappedLog), or the plain one if the toolchain has another log.go or a
// step of the swap fails (#2054). GOROOT goes by a link: go replaces no file
// below GOMODCACHE, where a downloaded toolchain is. The link has a fixed
// name in GOCACHE, so later runs find their builds there. The toolchain's own
// go builds: the one in PATH can be another version.
func logging(tmp string) builder {
	plain := builder{command: "go"}
	out, _ := exec.Command("go", "env", "GOROOT", "GOCACHE").Output() // no output: no known log.go
	goroot, cache, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	log := filepath.Join("src", "internal", "testlog", "log.go")
	known, _ := os.ReadFile(filepath.Join(goroot, log))
	if fmt.Sprintf("%x", sha256.Sum256(known)) != knownLog {
		return plain
	}
	link := filepath.Join(cache, fmt.Sprintf("todd-goroot-%x", sha256.Sum256([]byte(goroot))))
	swapped, overlay := filepath.Join(tmp, "log.go"), filepath.Join(tmp, "log_overlay.json")
	b := builder{
		command: filepath.Join(link, "bin", "go"),
		env:     append(os.Environ(), "GOROOT="+link, "GOTOOLCHAIN=local"),
		overlay: map[string]string{filepath.Join(link, log): swapped},
	}
	replace, _ := json.Marshal(map[string]any{"Replace": b.overlay}) // strings only: cannot fail
	_ = os.Symlink(goroot, link)                                     // an error: it is there, or the build fails
	written := errors.Join(os.WriteFile(swapped, []byte(swappedLog), os.ModePerm), os.WriteFile(overlay, replace, os.ModePerm))
	try := exec.Command(b.command, "build", "-overlay="+overlay, "internal/testlog")
	try.Env = b.env
	if errors.Join(written, try.Run()) != nil {
		return plain
	}
	return b
}

// buildAll builds the test binaries of pkgs, at most one per CPU at a time,
// with their test files as code (asCodeFiles), so the coverage shows their
// lines too (#224). The cover tool reads no file that is only in an overlay,
// so the files as code go into the tree, beside the test files, before the
// builds, and are gone after them (#986). An overlay hides them from the
// other packages' builds: as code, test files can make an import cycle.
// Where a package does not build so (an external test that imports its own
// package, ...), its test files build as they are.
func buildAll(pkgs []testPackage, tmp string) (err error) {
	added := map[string]string{} // the files as code, as an overlay that hides them
	defer func() {
		for file := range added {
			err = errors.Join(err, os.Remove(file))
		}
	}()
	overlays := make([]map[string]string, len(pkgs)) // of the test files
	for i, p := range pkgs {
		overlays[i] = map[string]string{}
		for name, src := range asCodeFiles(p.dir, p.tests) {
			file := filepath.Join(p.dir, name)
			if src == nil {
				overlays[i][file] = ""
				continue
			}
			to := file
			if slices.Contains(p.tests, name) { // it stays a test file: cover does not read it
				to = filepath.Join(tmp, strconv.Itoa(i)+"_"+name)
				overlays[i][file] = to
			}
			err := writeNew(to, src)
			if to == file && !errors.Is(err, os.ErrExist) { // never remove a file the tree has
				added[file] = ""
			}
			if err != nil {
				return err
			}
		}
	}
	builds := logging(tmp)
	return perCPU(len(pkgs), func(i int) error {
		p := pkgs[i]
		pkgs[i].logs = builds.overlay != nil
		start := time.Now()
		defer func() { pkgs[i].built = time.Since(start) }()
		compile := func(replace map[string]string) ([]byte, error) {
			overlay := filepath.Join(tmp, strconv.Itoa(i)+"_overlay.json")
			replace = maps.Clone(replace)
			maps.Copy(replace, builds.overlay)
			b, _ := json.Marshal(map[string]any{"Replace": replace}) // strings only: cannot fail
			written := os.WriteFile(overlay, b, os.ModePerm)
			build := exec.Command(builds.command, "test", "-c", "-cover", "-coverpkg=./...", "-overlay="+overlay, "-o", p.binary, p.path)
			build.Env = builds.env
			out, err := build.CombinedOutput()
			return out, errors.Join(written, err)
		}
		replace := maps.Clone(added)
		maps.DeleteFunc(replace, func(file, _ string) bool { return filepath.Dir(file) == p.dir })
		maps.Copy(replace, overlays[i])
		_, err := compile(replace)
		if err == nil {
			_, err = os.Stat(p.binary) // test files without tests become code: no test files, go test -c writes nothing
		}
		if err == nil {
			return nil
		}
		if b, err := compile(added); err != nil {
			return fmt.Errorf("go test -c %s: %w\n%s", p.path, err, b)
		}
		return nil
	})
}

// writeNew writes src to a new file; one that exists is an error.
func writeNew(file string, src []byte) error {
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, os.ModePerm)
	_, werr := f.Write(src) // not opened: an error too
	return errors.Join(err, werr, f.Close())
}

// asCodeFiles are the test files of the package in dir (as go list names
// them) as code, by name: x_test.go is nil and x_test_todd.go has its code,
// unless asCode keeps it; the wrappers are in zz_todd_test.go. None if a
// file does not parse.
func asCodeFiles(dir string, tests []string) map[string][]byte {
	files := map[string][]byte{}
	var wrappers []string
	var pkg string
	for _, name := range tests {
		src, _ := os.ReadFile(filepath.Join(dir, name)) // unreadable: it does not parse either
		out, ws, keep, err := asCode(src)
		if err != nil {
			return nil
		}
		files[name] = out
		if !keep {
			files[name] = nil
			files[strings.TrimSuffix(name, ".go")+"_todd.go"] = out
		}
		wrappers = append(wrappers, ws...)
		f, _ := parser.ParseFile(token.NewFileSet(), "", out, parser.PackageClauseOnly) // asCode parsed it
		pkg = f.Name.Name
	}
	if len(wrappers) > 0 {
		files["zz_todd_test.go"] = []byte("package " + pkg + "\n\nimport \"testing\"\n\n" + strings.Join(wrappers, "\n") + "\n")
	}
	return files
}

// runAll runs units, each alone and at most one per CPU at a time, with the
// counters of unit i in dir<i>.
func runAll(units []*unit, dir, timeout string, dirs map[string]string) error {
	return perCPU(len(units), func(i int) error {
		return ran(units[i], dir+strconv.Itoa(i), timeout, dirs)
	})
}

// perCPU calls do for 0 to n-1, at most one call per CPU at a time, and gives
// the errors of all of them.
func perCPU(n int, do func(i int) error) error {
	errs := make([]error, n)
	slots := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			errs[i] = do(i)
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
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}
	child, _ := os.MkdirTemp(dir, "child-") // its child processes' counters (#1740); no folder: blocks says so
	logs := dir + ".reads"
	_ = os.Mkdir(logs, os.ModePerm) // no folder: no log, it reads everything
	var out bytes.Buffer
	test := exec.Command(u.binary, "-test.v=test2json", "-test.count=1", "-test.run="+runPattern(u.Test),
		"-test.timeout="+timeout, "-test.gocoverdir="+dir, "-test.paniconexit0") // os.Exit(0) in a test fails it, as under go test (#1790)
	test.Dir = u.dir
	test.Env = append(coverEnv(child), "TODD_READS="+filepath.Join(logs, "r"))
	stderr, _ := os.Create(dir + ".stderr") // a file: a process that the test leaves behind holds nothing up; none: closed for the test
	test.Stdout, test.Stderr = &out, stderr
	start := time.Now()
	u.Failed = test.Run() != nil
	u.Elapsed = time.Since(start)
	_ = stderr.Close()
	u.Read = logged(u, logs)
	if ps := test.ProcessState; ps != nil {
		u.CPU = ps.UserTime() + ps.SystemTime()
	}
	conv := exec.Command("go", "tool", "test2json")
	conv.Stdin = &out
	events, err := conv.Output()
	if err != nil {
		return fmt.Errorf("test2json %s %s: %w", u.Package, u.Test, err)
	}
	u.Outside = u.Failed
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
		if e.Action == "fail" && e.Test != "" {
			u.Outside = false
		}
		if e.Action == "run" {
			names[e.Test] = true
		}
	}
	if u.Failed { // go prints a panic there; its lines are output only, never events (#2096)
		printed, _ := os.ReadFile(dir + ".stderr")
		u.Output = append(u.Output, strings.FieldsFunc(string(printed), func(c rune) bool { return c == '\n' })...)
	}
	lost := strconv.Itoa(test.ProcessState.ExitCode()) == lostExit // it ended before its test or in it (#2054)
	if !lost {
		u.sets = direct(u.Test, names)
	}
	u.gone = !names[u.Test] && !lost
	byTest, testErr := blocks(u, dir, dirs)
	byChild, childErr := blocks(u, child, dirs)
	u.Ran = merged(byTest, byChild)
	return errors.Join(testErr, childErr)
}

// reads are the files a unit read, relative to the module root, sorted, each
// once (#1528).
type reads struct {
	All   bool     `json:",omitempty"` // the log can't tell: it may have read every file
	Files []string `json:",omitempty"` // opened, there or not
	Dirs  []string `json:",omitempty"` // listed
	Stats []string `json:",omitempty"` // asked for by stat
	// Programs are the programs outside the module that it opened or started,
	// by the path that their links lead to, without its own test binary
	// (#2068): what they read is in no log.
	Programs []string `json:",omitempty"`
}

// logged are the reads of unit u, which ran with its processes' logs
// (swappedLog) in the folder logs, and the files its package's tests embed;
// nil if its binary logs nothing (#2054). It reads everything if it failed (a
// process that died leaves a cut log), if there is no log, and if one can't be
// read: a folder there stands for a lost line.
func logged(u *unit, logs string) *reads {
	if !u.logs {
		return nil
	}
	files, _ := os.ReadDir(logs) // no folder: no log
	if u.Failed || len(files) == 0 {
		return &reads{All: true}
	}
	log := []byte("# test log\n")
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(logs, f.Name()))
		if err != nil {
			return &reads{All: true}
		}
		log = append(log, b...)
	}
	r := readsOf(log, u.dir, u.root)
	own, _ := filepath.EvalSymlinks(u.binary) // started again it has a log of its own, and its path is new in each run (#2068)
	helper, _ := os.Executable()              // the unit's /proc/self/exe leads to it here
	r.Programs = slices.DeleteFunc(r.Programs, func(program string) bool { return program == own || program == helper })
	r.Files = slices.Compact(slices.Sorted(slices.Values(slices.Concat(r.Files, u.embeds))))
	return &r
}

// readsOf are the reads in log, in the form of Go's test log, of a test
// process that ran in dir, of files in the module at root. The names resolve
// by cmd/go's rules (computeTestInputsID). A log in another form reads
// everything.
func readsOf(log []byte, dir, root string) reads {
	lines, ok := strings.CutPrefix(string(log), "# test log\n")
	if !ok {
		return reads{All: true}
	}
	realRoot, _ := filepath.EvalSymlinks(root) // it is there: the units run in it
	files, dirs, stats, programs := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for line := range strings.Lines(lines) {
		op, name, ok := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		if !ok {
			return reads{All: true}
		}
		if !filepath.IsAbs(name) {
			name = dir + "/" + name // not cleaned: a ".." after a link leads elsewhere
		}
		into := files
		switch op {
		case "getenv":
			continue
		case "chdir":
			dir = name
			into = stats // cmd/go hashes its stat too
		case "stat":
			into = stats
		case "open":
			if info, err := os.Stat(name); err == nil && info.IsDir() {
				into = dirs
			}
		default:
			return reads{All: true}
		}
		parts := strings.Split(name, "/")
		for i, part := range parts {
			if part != ".." {
				continue
			}
			if _, err := os.Readlink(filepath.Clean(strings.Join(parts[:i], "/"))); err == nil {
				return reads{All: true} // a ".." after a link, which may lead elsewhere later
			}
		}
		addWithin(root, realRoot, name, into)
		target, ok := followed(name) // through a link: its target too
		if !ok {
			return reads{All: true}
		}
		if rel, err := filepath.Rel(realRoot, target); err == nil && filepath.IsLocal(rel) {
			into[filepath.ToSlash(rel)] = true
		} else if op == "open" && isProgram(target) {
			programs[target] = true
		}
	}
	return reads{Files: slices.Sorted(maps.Keys(files)), Dirs: slices.Sorted(maps.Keys(dirs)), Stats: slices.Sorted(maps.Keys(stats)), Programs: slices.Sorted(maps.Keys(programs))}
}

// isProgram: the file at name is there and can run. os.StartProcess leaves an
// open line, so an opened one may have been started (#2068).
func isProgram(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0
}

// addWithin puts the absolute name into the set, relative to the root, if it
// is inside it by its given or its real name.
func addWithin(root string, realRoot string, name string, into map[string]bool) {
	for _, base := range []string{root, realRoot} { // the root may be named through a link, the log has real names (#2054)
		if rel, err := filepath.Rel(base, name); err == nil && filepath.IsLocal(rel) {
			into[filepath.ToSlash(rel)] = true
		}
	}
}

// followed is the absolute name with the links on its way followed, there or
// not; not ok if one leads to nothing, or a ".." comes after a name that is
// not there: what it names may come later.
func followed(name string) (string, bool) {
	if target, err := filepath.EvalSymlinks(name); err == nil {
		return target, true
	}
	if _, err := os.Lstat(name); err == nil {
		return "", false
	}
	last := strings.LastIndex(name, "/") // filepath.Dir would clean a ".." away
	dir, ok := followed(name[:last])
	return filepath.Join(dir, name[last:]), ok && name[last:] != "/.."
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
		if test, ok := strings.CutSuffix(name, "_test_todd.go"); ok { // a test file as code (asCodeFiles)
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
