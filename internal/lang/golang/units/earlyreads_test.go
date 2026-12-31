package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// earlyRead is what a unit read, as the helper's output has it; nil: no
// record.
type earlyRead struct {
	All                bool
	Files, Dirs, Stats []string
	Programs           []string
}

// earlyModule reads files before, after and beside its tests (#2054).
var earlyModule = map[string]string{
	"go.mod":               "module example.com/m\n\ngo 1.24\n",
	"p/testdata/main.txt":  "x\n",
	"p/testdata/rel.txt":   "x\n",
	"p/testdata/after.txt": "x\n",
	"q/testdata/q.txt":     "x\n",
	"p/p_test.go": `package p

import (
	"os"
	"testing"
)

func read(name string) {
	if _, err := os.ReadFile(name); err != nil {
		panic(err)
	}
}

func TestMain(m *testing.M) {
	read("testdata/main.txt")
	read("../q/testdata/q.txt")
	if err := os.Chdir("testdata"); err != nil {
		panic(err)
	}
	code := m.Run()
	read("after.txt")
	os.Exit(code)
}

func TestReads(t *testing.T) { read("rel.txt") }

func TestReadsNothing(t *testing.T) {}
`,
	"l/lib.txt": "x\n",
	"l/l.go":    "package l\n\nimport \"os\"\n\nvar Lib, _ = os.ReadFile(\"../l/lib.txt\")\n",
	"i/in.txt":  "x\n",
	"i/var.txt": "x\n",
	"i/i_test.go": `package i

import (
	"os"
	"testing"

	"example.com/m/l"
)

var inVar, _ = os.ReadFile("var.txt")

var inInit []byte

func init() { inInit, _ = os.ReadFile("in.txt") }

func TestInit(t *testing.T) {
	if len(inVar) == 0 || len(inInit) == 0 || len(l.Lib) == 0 {
		t.Fatal("a file was not read")
	}
}
`,
	"c/c.txt":     "x\n",
	"c/again.txt": "x\n",
	"c/c_test.go": `package c

import (
	"os"
	"os/exec"
	"syscall"
	"testing"
)

// A test may close each file it finds open.
func TestCloses(t *testing.T) {
	for fd := 3; fd < 256; fd++ {
		var s syscall.Stat_t
		if syscall.Fstat(fd, &s) == nil && s.Mode&syscall.S_IFMT == syscall.S_IFREG {
			_ = syscall.Close(fd)
		}
	}
	if _, err := os.ReadFile("c.txt"); err != nil {
		t.Fatal(err)
	}
}

func TestNoneLeft(t *testing.T) {
	var old syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &old); err != nil {
		t.Fatal(err)
	}
	none := old
	none.Cur = 0
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &none); err != nil {
		t.Fatal(err)
	}
	_, err := os.ReadFile("c.txt")
	if back := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &old); back != nil || err == nil {
		t.Fatal("a descriptor was left", back)
	}
}

func TestNewline(t *testing.T) { _, _ = os.ReadFile("a\nb") }

func again(t *testing.T, env []string) {
	if os.Getenv("AGAIN") != "" {
		if _, err := os.ReadFile("again.txt"); err != nil {
			t.Fatal(err)
		}
		return
	}
	self := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	self.Env = append(env, "AGAIN=1")
	if out, err := self.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestAgain(t *testing.T) { again(t, os.Environ()) }

// Without todd's variable a process writes no log.
func TestOutside(t *testing.T) { again(t, nil) }
`,
}

// A unit's record has what its process read from its start to its end
// (#2054): in TestMain, before and after the tests, in init, in a package
// variable, in the initialiser of a linked package, and by a relative name
// after a chdir. A process that the test starts from its own binary counts
// too. A read that can't be written down means every file.
func TestRunTellsEarlyReads(t *testing.T) {
	got := earlyReads(t, earlyModule)

	main := []string{"p/testdata/after.txt", "p/testdata/main.txt", "q/testdata/q.txt"}
	want := map[string]*earlyRead{
		"TestReads":        {Files: []string{main[0], main[1], "p/testdata/rel.txt", main[2]}, Stats: []string{"p/testdata"}},
		"TestReadsNothing": {Files: main, Stats: []string{"p/testdata"}},
		"TestInit":         {Files: []string{"i/in.txt", "i/var.txt", "l/lib.txt"}},
		"TestCloses":       {Files: []string{"c/c.txt"}},
		"TestNoneLeft":     {All: true},
		"TestNewline":      {All: true},
		"TestAgain":        {Files: []string{"c/again.txt"}},
		"TestOutside":      {},
	}
	for test, r := range want {
		if !reflect.DeepEqual(got[test], r) {
			t.Errorf("%s read %+v, want %+v", test, got[test], r)
		}
	}
}

// earlyInit is a module whose one test reads a file in init.
var earlyInit = map[string]string{
	"go.mod":      "module example.com/m\n\ngo 1.24\n",
	"i/in.txt":    "x\n",
	"i/i_test.go": "package i\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc init() { _, _ = os.ReadFile(\"in.txt\") }\n\nfunc TestInit(t *testing.T) {}\n",
}

// The builds use the go of the toolchain that go env names, and work with one
// below GOMODCACHE, where GOTOOLCHAIN puts it (#2054). The go in PATH, which
// may be another version, builds nothing here.
func TestRunTellsEarlyReadsWithADownloadedToolchain(t *testing.T) {
	goroot := realGoroot(t)
	goInPath(t, goroot, t.TempDir(), "test|build) exit 1;;")
	t.Setenv("GOMODCACHE", filepath.Dir(goroot))

	got := earlyReads(t, earlyInit)

	if want := (&earlyRead{Files: []string{"i/in.txt"}}); !reflect.DeepEqual(got["TestInit"], want) {
		t.Errorf("read %+v, want %+v", got["TestInit"], want)
	}
}

// With a log.go that todd does not know, or when the swap fails, the units
// have no record (#2054): an empty one would say that they read nothing.
func TestRunTellsNoReadsWithoutTheSwap(t *testing.T) {
	// A toolchain that works: links to the real one, but for one file.
	goroot, other := realGoroot(t), t.TempDir()
	from, to := goroot, other
	for _, next := range []string{"src", "internal", "testlog", "log.go"} {
		entries, err := os.ReadDir(from)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() != next {
				err = errors.Join(err, os.Symlink(filepath.Join(from, e.Name()), filepath.Join(to, e.Name())))
			}
		}
		from, to = filepath.Join(from, next), filepath.Join(to, next)
		if next != "log.go" {
			err = errors.Join(err, os.Mkdir(to, 0o755))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	log, err := os.ReadFile(from)
	if err := errors.Join(err, os.WriteFile(to, append(log, "\n// changed\n"...), 0o644)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, goroot, cache string }{
		{"another log.go", other, t.TempDir()},
		{"no place for the link", goroot, filepath.Join(t.TempDir(), "none")},
	} {
		t.Run(c.name, func(t *testing.T) {
			goInPath(t, c.goroot, c.cache, "")

			got := earlyReads(t, earlyInit)

			if r, ran := got["TestInit"]; !ran || r != nil {
				t.Errorf("ran %v, read %+v; want a run without a record", ran, r)
			}
		})
	}
}

// The logs of a unit's processes make its record (#2054). None at all, a
// folder in the place of a line, or a failed test mean every file.
func TestRanReadsTheLogs(t *testing.T) {
	for _, c := range []struct {
		name, script string
		logs         bool
		want         *reads
	}{
		{"two processes", `echo "open $PWD/b" >"$TODD_READS.2"; echo "open $PWD/a" >"$TODD_READS.1"`, true, &reads{Files: []string{"a", "b"}}},
		{"nothing read", `: >"$TODD_READS.1"`, true, &reads{}},
		{"no log", "true", true, &reads{All: true}},
		{"a lost line", `: >"$TODD_READS.1"; mkdir "$TODD_READS.1.lost"`, true, &reads{All: true}},
		{"failed", `: >"$TODD_READS.1"; exit 1`, true, &reads{All: true}},
		{"no swap", `: >"$TODD_READS.1"`, false, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			u := &unit{Test: "TestA", dir: dir, root: dir, binary: script(t, c.script), logs: c.logs}

			_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

			if !reflect.DeepEqual(u.Read, c.want) {
				t.Errorf("read %+v, want %+v", u.Read, c.want)
			}
		})
	}
}

// The log has real names (#2054), and the module's root may be named through a
// link: a link in the module still counts as itself and as its target.
func TestReadsOfARootNamedThroughALink(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{"a.txt": "x\n"})
	root := filepath.Join(t.TempDir(), "root")
	if err := errors.Join(os.Symlink("a.txt", filepath.Join(dir, "l")), os.Symlink(dir, root)); err != nil {
		t.Fatal(err)
	}

	got := readsOf([]byte("# test log\nopen "+dir+"/l\n"), root, root)

	if want := (reads{Files: []string{"a.txt", "l"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}

// earlyReads runs the helper on a module of files: what each unit read, by
// its test.
func earlyReads(t *testing.T, files map[string]string) map[string]*earlyRead {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, files)
	t.Chdir(dir)
	stdin(t, "null")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	out := make(chan []byte)
	go func() { b, _ := io.ReadAll(r); out <- b }()

	err = run("1m")

	os.Stdout = stdout
	_ = w.Close()
	var got struct {
		Units []struct {
			Test   string
			Failed bool
			Output []string
			Read   *earlyRead
		}
	}
	if b := <-out; err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("run: %v, output %q", err, b)
	}
	read := map[string]*earlyRead{}
	for _, u := range got.Units {
		if u.Failed {
			t.Errorf("%s failed: %q", u.Test, u.Output)
		}
		read[u.Test] = u.Read
	}
	return read
}

// realGoroot is the GOROOT of the go in PATH.
func realGoroot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// goInPath puts a go command first in PATH that names goroot and cache for
// go env, does what arm says, a branch of a shell's case, and is the real go
// for the rest.
func goInPath(t *testing.T, goroot, cache, arm string) {
	t.Helper()
	bin := t.TempDir()
	script := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\nenv) printf '%%s\\n' '%s' '%s';;\n%s\n*) exec '%s/bin/go' \"$@\";;\nesac\n", goroot, cache, arm, realGoroot(t))
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
}
