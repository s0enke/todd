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
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

type block struct {
	File     string
	From, To int
}

type unit struct {
	Package, Test string
	Ran           []block
	Failed        bool // failed under coverage: may have run other code without it
	dir, binary   string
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
	dirs := map[string]string{} // import path -> dir relative to root
	var units []*unit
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
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
			continue
		}
		binary := filepath.Join(tmp, strconv.Itoa(i)+".test")
		build := exec.Command("go", "test", "-c", "-cover", "-coverpkg=./...", "-o", binary, p.ImportPath)
		if b, err := build.CombinedOutput(); err != nil {
			return fmt.Errorf("go test -c %s: %w\n%s", p.ImportPath, err, b)
		}
		list := exec.Command(binary, "-test.list", ".")
		list.Dir = p.Dir
		names, err := list.Output()
		if err != nil {
			return fmt.Errorf("%s -test.list: %w", p.ImportPath, err)
		}
		for _, name := range strings.Fields(string(names)) {
			units = append(units, &unit{Package: p.ImportPath, Test: name, dir: p.Dir, binary: binary})
		}
	}

	errs := make([]error, len(units))
	slots := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, u := range units {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			u.Ran, errs[i] = ran(u, filepath.Join(tmp, "u"+strconv.Itoa(i)), timeout, dirs)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		Units    []*unit
		Embedded []string
	}{units, embedded})
}

// coverEnv is the environment of a unit that writes its counters to dir:
// the inherited one, with -cover added to GOFLAGS.
func coverEnv(dir string) []string {
	return append(os.Environ(), "GOFLAGS="+os.Getenv("GOFLAGS")+" -cover", "GOCOVERDIR="+dir)
}

// ran runs one unit with its counters in dir and returns the blocks it ran.
// A unit that fails here is marked Failed: coverage may have changed what
// it ran.
func ran(u *unit, dir, timeout string, dirs map[string]string) ([]block, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	test := exec.Command(u.binary, "-test.count=1", "-test.run=^"+regexp.QuoteMeta(u.Test)+"$",
		"-test.timeout="+timeout, "-test.gocoverdir="+dir)
	test.Dir = u.dir
	test.Env = coverEnv(dir)
	u.Failed = test.Run() != nil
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
		blocks = append(blocks, block{File: path.Join(pkg, path.Base(file)), From: from, To: to})
	}
	return blocks, sc.Err()
}
