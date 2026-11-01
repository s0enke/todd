// PoC for #329, part 2: which key keeps outcomes across commits?
//
//	replay <tree dir>...   (trees of consecutive commits, oldest first)
//
// For each pair of neighbours and each package with tests, it compares two
// keys of a unit of that package:
//
//   - tree: every file of the tree (what the shadow copy holds)
//   - closure: the files the test binary of the package can see: every
//     module package it links (go list -deps -test, structured output) with
//     its files (the package's own test files only for itself) and its
//     testdata, plus go.mod and go.sum
//
// and prints how many packages keep their key. A kept key = every outcome
// of that package's units is reused after the commit.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type pkg struct {
	ImportPath, Dir, ForTest string
	Match, Deps                      []string
	Standard                         bool
}

// hashes is path (relative to root) -> sha256 of content and mode.
func hashes(root string) map[string]string {
	out := map[string]string{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, _ := d.Info()
		sum := sha256.Sum256(append(b, []byte(info.Mode().String())...))
		rel, _ := filepath.Rel(root, p)
		out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	return out
}

func key(files map[string]string, paths []string) string {
	h := sha256.New()
	for _, p := range slices.Sorted(slices.Values(paths)) {
		fmt.Fprintf(h, "%s\x00%s\n", p, files[p])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// closures: package with tests -> its closure key.
func closures(root string, files map[string]string) map[string]string {
	cmd := exec.Command("go", "list", "-e", "-deps", "-test", "-json", "./...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, root, err)
		os.Exit(1)
	}
	all := map[string]pkg{}
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p pkg
		if err := dec.Decode(&p); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		all[p.ImportPath] = p
	}
	dirOf := map[string]string{} // module package -> dir relative to root
	for name, p := range all {
		if len(p.Match) > 0 && p.ForTest == "" {
			rel, err := filepath.Rel(root, p.Dir)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			dirOf[name] = filepath.ToSlash(rel)
		}
	}
	keys := map[string]string{}
	for name := range dirOf {
		bin, ok := all[name+".test"]
		if !ok {
			continue // no tests
		}
		linked := map[string]bool{name: true}
		for _, d := range bin.Deps {
			if f := all[d].ForTest; f != "" {
				d = f
			}
			if _, mod := dirOf[d]; mod {
				linked[d] = true
			}
		}
		paths := []string{"go.mod", "go.sum"}
		for p := range linked {
			dir := dirOf[p]
			for f := range files {
				rest, ok := strings.CutPrefix(f, dir+"/")
				if dir == "." {
					rest, ok = f, true
				}
				if !ok {
					continue
				}
				own := !strings.Contains(rest, "/") // a file of the package's dir
				data := strings.HasPrefix(rest, "testdata/")
				if (own || data) && (p == name || !strings.HasSuffix(rest, "_test.go")) {
					paths = append(paths, f)
				}
			}
		}
		keys[name] = key(files, paths)
	}
	return keys
}

func main() {
	trees := os.Args[1:]
	var prevTree string
	var prev map[string]string
	var treeKept, pkgs, kept, pairs int
	lost := map[string]int{} // package -> commits that changed its closure
	for i, t := range trees {
		t, _ = filepath.Abs(t) // go list gives absolute dirs
		files := hashes(t)
		tk := key(files, slices.Collect(maps.Keys(files)))
		ks := closures(t, files)
		if i > 0 {
			pairs++
			same, n := 0, 0
			for p, k := range ks {
				if old, ok := prev[p]; ok {
					n++
					if old == k {
						same++
					} else {
						lost[p]++
					}
				}
			}
			tsame := 0
			if tk == prevTree {
				tsame = 1
			}
			treeKept += tsame
			pkgs += n
			kept += same
			fmt.Printf("%s: tree kept %d, closure kept %d of %d packages\n", filepath.Base(t), tsame, same, n)
		}
		prevTree, prev = tk, ks
	}
	for _, p := range slices.Sorted(maps.Keys(lost)) {
		fmt.Printf("lost  %-50s %d\n", p, lost[p])
	}
	fmt.Printf("TOTAL %d commits: tree key kept %d/%d, closure keys kept %d/%d (%.0f%%)\n",
		pairs, treeKept, pairs, kept, pkgs, 100*float64(kept)/float64(max(pkgs, 1)))
}
