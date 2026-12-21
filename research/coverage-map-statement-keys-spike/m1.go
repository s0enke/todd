package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang/golang"
)

// corpus names where a profile's files lie.
type corpus struct{ root, strip string }

// rel is a profile's file under root; test: a test file instrumented as code.
func (c corpus) rel(name string) (rel string, test, ok bool) {
	name, ok = strings.CutPrefix(name, c.strip)
	if !ok || path.Base(name) == "zz_todd_test.go" {
		return "", false, false
	}
	if t, ok := strings.CutSuffix(name, "_test_todd.go"); ok {
		return t + "_test.go", true, true
	}
	return name, false, true
}

// m1 ROOT STRIP PROFILE...: the mapping risk. Does a statement count by
// go/ast (2a, 2a+) agree with cover's NumStmt, block by block, and do the
// statement numbers agree with 2b's?
func m1(args []string) error {
	c := corpus{args[0], args[1]}
	byFile, err := profileBlocks(args[2:], false)
	if err != nil {
		return err
	}
	var files, skipped, missing, blocks, eqBase, eqPlus, stmts, stmtsPlus, noBase, noPlus int
	var zero, zeroLine, zeroCollide, outside, funcs, funcsBase, funcsPlus, ordBase, ordPlus, dupKeys, testFiles, testBlocks int
	cause, noKind, outsideKind := map[string]int{}, map[string]int{}, map[string]int{}
	ex := examples{}
	for _, name := range sortedKeys(byFile) {
		rel, test, ok := c.rel(name)
		if !ok {
			skipped++
			continue
		}
		src, err := os.ReadFile(filepath.Join(c.root, rel))
		if err != nil {
			missing++
			continue
		}
		in, err := analyze(src, test)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		files++
		bs := byFile[name]
		ks := in.keys(bs)
		if test {
			testFiles++
			testBlocks += len(bs)
		}
		cntB, cntP := make([]int, len(bs)), make([]int, len(bs))
		ordsB, ordsP := make([][]int, len(bs)), make([][]int, len(bs))
		why := make([]string, len(bs))
		for _, s := range in.Stmts {
			if s.Extra == "" {
				stmts++
				if i := blockAt(bs, s.Pos); i >= 0 {
					cntB[i]++
					ordsB[i] = append(ordsB[i], s.OrdBase)
				} else {
					noBase++
					kind := s.Kind
					if s.Label {
						kind = "label cover splits"
					} else if strings.HasSuffix("."+s.FnKey, "._") {
						kind = "in func _"
					}
					noKind[kind]++
					ex.add("2a statement in no block ("+kind+")", "%s:%s %s in %s", rel, s.Pos, s.Kind, s.FnKey)
				}
			}
			stmtsPlus++
			p := s.Pos
			if s.Label {
				p = s.Before
			}
			if i := blockAt(bs, p); i >= 0 {
				cntP[i]++
				ordsP[i] = append(ordsP[i], s.OrdPlus)
				if s.Extra != "" {
					why[i] = s.Extra
				} else if s.Label {
					why[i] = "label"
				}
			} else {
				noPlus++
				ex.add("2a+ statement in no block", "%s:%s %s %s in %s", rel, s.Pos, s.Kind, s.Extra, s.FnKey)
			}
		}
		starts := map[int]bool{}
		if lines, err := (golang.Go{}).StatementLines(src); err == nil {
			for _, start := range lines {
				starts[start] = true
			}
		}
		fnB, fnP := map[string]bool{}, map[string]bool{}
		zeroAt := map[Key]int{}
		for i, b := range bs {
			blocks++
			k := ks[i]
			if _, ok := fnB[k.Func]; !ok {
				fnB[k.Func], fnP[k.Func] = true, true
			}
			if cntB[i] == b.N {
				eqBase++
			} else {
				w := why[i]
				if w == "" {
					w = "other"
				}
				cause[w]++
				ex.add("2a count differs ("+w+")", "%s:%s cover %d, 2a %d, 2a+ %d, in %s", rel, b, b.N, cntB[i], cntP[i], k.Func)
			}
			if cntP[i] == b.N {
				eqPlus++
			} else {
				ex.add("2a+ count differs", "%s:%s cover %d, 2a+ %d, in %s", rel, b, b.N, cntP[i], k.Func)
			}
			same := func(ords []int) bool {
				if len(ords) != b.N {
					return false
				}
				for j, o := range ords {
					if o != k.Ord+j {
						return false
					}
				}
				return true
			}
			if same(ordsB[i]) {
				ordBase++
			} else {
				fnB[k.Func] = false
			}
			if same(ordsP[i]) {
				ordPlus++
			} else {
				fnP[k.Func] = false
				ex.add("2a+ numbers differ from 2b", "%s:%s 2b [%d,%d) 2a+ %v in %s", rel, b, k.Ord, k.Ord+k.N, ordsP[i], k.Func)
			}
			if b.N == 0 {
				zero++
				zk := Key{Func: k.Func, Ord: k.Ord}
				zeroAt[zk]++
				if zeroAt[zk] == 2 {
					zeroCollide++
					ex.add("two blocks with no statement at one number", "%s:%s in %s at %d", rel, b, k.Func, k.Ord)
				}
				for line := b.From.Line; line <= b.To.Line; line++ {
					if starts[line] {
						zeroLine++
						ex.add("block with no statement on a statement's start line", "%s:%s line %d", rel, b, line)
						break
					}
				}
			}
			if strings.Contains(k.Func, " ") || k.Func == "?" {
				outside++
				kind, _, _ := strings.Cut(k.Func, " ")
				outsideKind[kind]++
				ex.add("block outside every FuncDecl", "%s:%s keyed %q", rel, b, k.Func)
			}
		}
		for _, k := range sortedKeys(fnB) {
			funcs++
			if fnB[k] {
				funcsBase++
			}
			if fnP[k] {
				funcsPlus++
			}
		}
		seen := map[string]bool{}
		for _, fn := range in.Funcs {
			if _, has := fnB[fn.Key]; has && seen[fn.Key] {
				dupKeys++
				ex.add("two functions with blocks under one key", "%s %s", rel, fn.Key)
			}
			seen[fn.Key] = true
		}
	}
	fmt.Printf("files %d (test files as code %d with %d blocks), profile files skipped (wrappers or other module) %d, missing %d\n", files, testFiles, testBlocks, skipped, missing)
	fmt.Printf("blocks %d\n", blocks)
	fmt.Printf("2a  count == NumStmt: %d, differs: %d %v\n", eqBase, blocks-eqBase, cause)
	fmt.Printf("2a+ count == NumStmt: %d, differs: %d\n", eqPlus, blocks-eqPlus)
	fmt.Printf("2a  statements %d, in no block %d %v\n", stmts, noBase, noKind)
	fmt.Printf("2a+ statements %d, in no block %d\n", stmtsPlus, noPlus)
	fmt.Printf("blocks whose 2a numbers == 2b numbers: %d of %d; 2a+: %d\n", ordBase, blocks, ordPlus)
	fmt.Printf("functions with blocks %d; all blocks agree with 2b: 2a %d, 2a+ %d\n", funcs, funcsBase, funcsPlus)
	fmt.Printf("NumStmt-0 blocks %d; on a line where a statement starts (StatementLines) %d; two at one 2b number %d\n", zero, zeroLine, zeroCollide)
	fmt.Printf("blocks outside every FuncDecl %d %v\n", outside, outsideKind)
	fmt.Printf("functions sharing a key with another function with blocks: %d\n", dupKeys)
	ex.print()
	return nil
}

// toolCmd ROOT STRIP PROFILE...: the query side. Is the block list of
// go tool cover (no build, no run) the one of a real coverage build, and
// what does it cost for every file of the tree?
func toolCmd(args []string) error {
	c := corpus{args[0], args[1]}
	byFile, err := profileBlocks(args[2:], false)
	if err != nil {
		return err
	}
	var files, equal, blocks int
	ex := examples{}
	start := time.Now()
	for _, name := range sortedKeys(byFile) {
		rel, test, ok := c.rel(name)
		if !ok {
			continue
		}
		src, err := os.ReadFile(filepath.Join(c.root, rel))
		if err != nil {
			continue
		}
		in, err := analyze(src, test)
		if err != nil {
			return err
		}
		bs, err := toolBlocks(in.Src, true)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		files++
		blocks += len(bs)
		if slices.Equal(bs, byFile[name]) {
			equal++
		} else {
			ex.add("tool list differs from build list", "%s: tool %d blocks, build %d", rel, len(bs), len(byFile[name]))
		}
	}
	fmt.Printf("files in the build's profile %d, tool list == build list %d, blocks %d, one at a time, cover binary direct: %s\n", files, equal, blocks, time.Since(start).Round(time.Millisecond))
	ex.print()

	// Every .go file of the tree, the way a check would ask.
	var all []string
	_ = filepath.WalkDir(c.root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") && !strings.Contains(p, "/testdata/") {
			rel, _ := filepath.Rel(c.root, p)
			all = append(all, rel)
		}
		return nil
	})
	start = time.Now()
	tb := treeBlocks(c.root, all)
	wall := time.Since(start)
	failed, n := 0, 0
	for _, fb := range tb {
		if fb.Err != nil {
			failed++
		}
		n += len(fb.Blocks)
	}
	fmt.Printf("every .go file of the tree: %d files, %d blocks, %d failed, four at a time, direct: %s\n", len(all), n, failed, wall.Round(time.Millisecond))
	start = time.Now()
	for _, rel := range all[:min(len(all), 50)] {
		src, _ := os.ReadFile(filepath.Join(c.root, rel))
		_, _ = toolBlocks(src, false)
	}
	fmt.Printf("first %d files through `go tool cover`, one at a time: %s\n", min(len(all), 50), time.Since(start).Round(time.Millisecond))
	start = time.Now()
	for _, rel := range all[:min(len(all), 50)] {
		src, _ := os.ReadFile(filepath.Join(c.root, rel))
		_, _ = toolBlocks(src, true)
	}
	fmt.Printf("the same %d files, cover binary direct, one at a time: %s\n", min(len(all), 50), time.Since(start).Round(time.Millisecond))
	start = time.Now()
	for _, rel := range all {
		src, _ := os.ReadFile(filepath.Join(c.root, rel))
		_, _ = analyze(src, strings.HasSuffix(rel, "_test.go"))
	}
	fmt.Printf("go/ast analysis alone (2a), every file: %s\n", time.Since(start).Round(time.Millisecond))
	return nil
}
