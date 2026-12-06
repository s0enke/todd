// Command linkcheck is the linker side of the linker-reachability spike. It is
// stdlib only, as todd's embedded analyzers are.
//
//	linkcheck build ROOT OUT [flags...]  builds the test binary of every package
//	    of ROOT that has tests (go test -c -trimpath -gcflags=all=-l, unless
//	    flags are given), and writes OUT/index.json: per package the binary's
//	    content ID and its sorted symbol names (debug/elf). Binaries are deleted.
//	linkcheck diff BASE AFTER SYM...     prints the packages whose binary
//	    changed and, per SYM (a substring of a symbol name), the packages whose
//	    binary holds it before and after, as JSON.
package main

import (
	"bytes"
	"debug/elf"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type bin struct {
	Content string
	Syms    []string
	Seconds float64
	Err     string `json:",omitempty"`
}

func main() {
	switch os.Args[1] {
	case "build":
		build(os.Args[2], os.Args[3], os.Args[4:])
	case "diff":
		diff(os.Args[2], os.Args[3], os.Args[4:])
	}
}

func build(root, out string, flags []string) {
	if len(flags) == 0 {
		flags = []string{"-trimpath", "-gcflags=all=-l"}
	}
	os.MkdirAll(out, 0o755)
	cmd := exec.Command("go", "list", "-f", "{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}", "./...")
	cmd.Dir = root
	listed, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	pkgs := strings.Fields(string(listed))
	index := map[string]*bin{}
	var mu sync.Mutex
	sem := make(chan bool, 4)
	var wg sync.WaitGroup
	t0 := time.Now()
	for _, p := range pkgs {
		wg.Add(1)
		sem <- true
		go func() {
			defer func() { <-sem; wg.Done() }()
			b := &bin{}
			file := filepath.Join(out, strings.ReplaceAll(p, "/", "_")+".test")
			t := time.Now()
			args := append([]string{"test", "-c", "-o", file}, flags...)
			c := exec.Command("go", append(args, p)...)
			c.Dir = root
			if o, err := c.CombinedOutput(); err != nil {
				b.Err = string(o)
			} else {
				b.Seconds = time.Since(t).Seconds()
				b.Content, b.Syms = read(file)
				os.Remove(file)
			}
			mu.Lock()
			index[p] = b
			mu.Unlock()
		}()
	}
	wg.Wait()
	j, _ := json.Marshal(index)
	os.WriteFile(filepath.Join(out, "index.json"), j, 0o644)
	fmt.Printf("%d test binaries in %.1f s\n", len(pkgs), time.Since(t0).Seconds())
}

// read: the content ID (the build ID's last part, from the Go build ID note)
// and the symbol names of an ELF test binary.
func read(file string) (string, []string) {
	f, err := elf.Open(file)
	if err != nil {
		return "", nil
	}
	defer f.Close()
	content := ""
	if s := f.Section(".note.go.buildid"); s != nil {
		data, _ := s.Data()
		// note: namesz, descsz, type (4 bytes each), name "Go\x00\x00", then the ID
		if len(data) > 16 {
			id := string(bytes.TrimRight(data[16:], "\x00"))
			content = id[strings.LastIndex(id, "/")+1:]
		}
	}
	syms, _ := f.Symbols()
	var names []string
	for _, s := range syms {
		names = append(names, s.Name)
	}
	slices.Sort(names)
	return content, slices.Compact(names)
}

func load(dir string) map[string]*bin {
	b, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		panic(err)
	}
	m := map[string]*bin{}
	json.Unmarshal(b, &m)
	return m
}

func diff(base, after string, syms []string) {
	a, b := load(base), load(after)
	out := map[string]any{}
	var changed, errs []string
	for p, x := range b {
		if x.Err != "" {
			errs = append(errs, p)
			continue
		}
		if y, ok := a[p]; !ok || y.Content != x.Content {
			changed = append(changed, p)
		}
	}
	slices.Sort(changed)
	out["changed"] = changed
	out["errors"] = errs
	for _, s := range syms {
		var was, is []string
		for p, x := range a {
			if has(x.Syms, s) {
				was = append(was, p)
			}
		}
		for p, x := range b {
			if has(x.Syms, s) {
				is = append(is, p)
			}
		}
		slices.Sort(was)
		slices.Sort(is)
		out["sym "+s] = map[string][]string{"before": was, "after": is}
	}
	j, _ := json.MarshalIndent(out, "", " ")
	fmt.Println(string(j))
}

func has(names []string, sub string) bool {
	for _, n := range names {
		if strings.Contains(n, sub) {
			return true
		}
	}
	return false
}
