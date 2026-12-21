package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// cross ROOT STRIP DIRA DIRB: one source under the block lists of two Go
// versions (the profiles in DIRA and DIRB). Per function: do the 2b
// statement numbers agree?
func cross(args []string) error {
	c := corpus{args[0], args[1]}
	var by [2]map[string][]CBlock
	for i, dir := range args[2:4] {
		paths, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
		more, _ := filepath.Glob(filepath.Join(dir, "*.out"))
		var err error
		if by[i], err = profileBlocks(append(paths, more...), false); err != nil {
			return err
		}
	}
	type fnStat struct {
		n, zeros, blocks [2]int
		starts           [2]map[int]bool
	}
	var files, funcs, sumEq, listEq, refines, zerosEq, zeroFuncs int
	var blocks [2]int
	ex := examples{}
	for _, name := range sortedKeys(by[0]) {
		rel, test, ok := c.rel(name)
		bsB, has := by[1][name]
		if !ok || !has {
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
		files++
		stats := map[string]*fnStat{}
		for i, bs := range [2][]CBlock{by[0][name], bsB} {
			blocks[i] += len(bs)
			for _, k := range in.keys(bs) {
				st := stats[k.Func]
				if st == nil {
					st = &fnStat{starts: [2]map[int]bool{{}, {}}}
					stats[k.Func] = st
				}
				st.blocks[i]++
				if k.N == 0 {
					st.zeros[i]++
					continue
				}
				st.n[i] += k.N
				st.starts[i][k.Ord] = true
			}
		}
		for _, fn := range sortedKeys(stats) {
			st := stats[fn]
			funcs++
			if st.zeros[0] > 0 || st.zeros[1] > 0 {
				zeroFuncs++
			}
			if st.zeros[0] == st.zeros[1] {
				zerosEq++
			} else {
				ex.add("blocks with no statement differ in count", "%s %s: %d and %d", rel, fn, st.zeros[0], st.zeros[1])
			}
			if st.n[0] != st.n[1] {
				ex.add("statement total differs", "%s %s: %d and %d", rel, fn, st.n[0], st.n[1])
				continue
			}
			sumEq++
			sub := true
			for o := range st.starts[0] {
				sub = sub && st.starts[1][o]
			}
			if sub {
				refines++
			} else {
				ex.add("a block of A starts where no block of B starts", "%s %s", rel, fn)
			}
			if sub && len(st.starts[0]) == len(st.starts[1]) {
				listEq++
			}
		}
	}
	fmt.Printf("files in both %d, blocks A %d, B %d\n", files, blocks[0], blocks[1])
	fmt.Printf("functions with blocks %d: statement total equal %d; every block start of A is one of B (B splits A's blocks) %d; same starts %d\n", funcs, sumEq, refines, listEq)
	fmt.Printf("functions with a block with no statement %d; count of such blocks equal in A and B: %d of %d functions\n", zeroFuncs, zerosEq, funcs)
	ex.print()
	return nil
}

// m3 ROOT STRIP MAP PROFILE...: two statements on one line. How often, how
// often in two cover blocks, and on the map: does a unit run one of them
// and not the other? And today's line model: a unit whose block spans a
// line without holding a statement that starts there.
func m3(args []string) error {
	c := corpus{args[0], args[1]}
	m, err := loadMap(args[2])
	if err != nil {
		return err
	}
	byFile, err := profileBlocks(args[3:], false)
	if err != nil {
		return err
	}
	ran := map[string]map[int]map[CBlock]bool{} // file -> unit -> its blocks
	for ui, u := range m.Units {
		for _, b := range u.Ran {
			if ran[b.File] == nil {
				ran[b.File] = map[int]map[CBlock]bool{}
			}
			if ran[b.File][ui] == nil {
				ran[b.File][ui] = map[CBlock]bool{}
			}
			ran[b.File][ui][b.cblock()] = true
		}
	}
	var files, startLines, multi, multiBlocks, mapLines, mapMultiBlocks, split, splitPairs, over, overPairs, falseRun int
	ex := examples{}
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
		files++
		bs := byFile[name]
		at := map[int][]int{} // a start line -> the block of each statement that starts there
		for _, s := range in.Stmts {
			if s.Extra == "" {
				at[s.Pos.Line] = append(at[s.Pos.Line], blockAt(bs, s.Pos))
			}
		}
		units := ran[rel]
		for _, line := range slices.Sorted(maps.Keys(at)) {
			startLines++
			holds := map[CBlock]bool{}
			for _, i := range at[line] {
				if i >= 0 {
					holds[bs[i]] = true
				}
			}
			if len(at[line]) > 1 {
				multi++
				if len(holds) > 1 {
					multiBlocks++
					ex.add("two statements start on one line, in two blocks", "%s:%d", rel, line)
				}
			}
			if len(units) == 0 {
				continue
			}
			mapLines++
			if len(holds) > 1 {
				mapMultiBlocks++
			}
			splitHere, overHere, lineRun, holdRun := false, false, false, false
			for _, set := range units {
				n, byLine := 0, false
				for b := range set {
					if holds[b] {
						n++
					}
					if b.From.Line <= line && line <= b.To.Line {
						byLine = true
					}
				}
				lineRun = lineRun || byLine
				holdRun = holdRun || n > 0
				if n > 0 && n < len(holds) {
					splitHere = true
					splitPairs++
				}
				if byLine && n == 0 {
					overHere = true
					overPairs++
				}
			}
			if splitHere {
				split++
				ex.add("a unit ran one statement of the line and not the other", "%s:%d", rel, line)
			}
			if overHere {
				over++
				ex.add("a unit's block spans the line, but holds no statement that starts there", "%s:%d", rel, line)
			}
			if lineRun && !holdRun {
				falseRun++
				ex.add("the line counts as run by lines, and no unit ran a statement that starts there", "%s:%d", rel, line)
			}
		}
	}
	fmt.Printf("files %d, lines where a counted statement starts %d\n", files, startLines)
	fmt.Printf("lines where two or more statements start: %d; their statements lie in two or more cover blocks: %d\n", multi, multiBlocks)
	fmt.Printf("on the map (files a unit ran): start lines %d; with statements in two or more blocks %d; a unit ran one of them and not the other: %d lines, %d (line, unit) pairs\n", mapLines, mapMultiBlocks, split, splitPairs)
	fmt.Printf("today's line model (From <= line <= To): a unit counts for the line and ran no block holding a statement that starts there: %d lines, %d (line, unit) pairs; of those lines, no unit at all ran such a block: %d\n", over, overPairs, falseRun)
	ex.print()
	return nil
}

func gz(b []byte) int {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	_, _ = w.Write(b)
	_ = w.Close()
	return buf.Len()
}

// ranges are the sorted numbers as [from, to) runs.
func ranges(ords []int) [][2]int {
	sort.Ints(ords)
	var out [][2]int
	for _, o := range ords {
		if n := len(out); n > 0 && out[n-1][1] == o {
			out[n-1][1] = o + 1
		} else {
			out = append(out, [2]int{o, o + 1})
		}
	}
	return out
}

// m4 ROOT MAP: what the keys cost. The map's size with line blocks, as
// todd stores it, and with keys; the time to get the block lists, and to
// turn a map into keys and back.
func m4(args []string) error {
	root := args[0]
	m, err := loadMap(args[1])
	if err != nil {
		return err
	}
	fileSet := map[string]bool{}
	for _, u := range m.Units {
		for _, b := range u.Ran {
			fileSet[b.File] = true
		}
	}
	files := sortedKeys(fileSet)
	start := time.Now()
	tb := treeBlocks(root, files)
	tTool := time.Since(start)
	start = time.Now()
	for _, rel := range files {
		if src, err := os.ReadFile(filepath.Join(root, rel)); err == nil {
			_, _ = analyze(src, strings.HasSuffix(rel, "_test.go"))
		}
	}
	tAst := time.Since(start)
	start = time.Now()
	for _, rel := range files {
		if src, err := os.ReadFile(filepath.Join(root, rel)); err == nil {
			_, _ = (golang.Go{}).Shape(src)
		}
	}
	tShape := time.Since(start)

	type flatKey struct {
		File, Func string
		Ord, N, Z  int
	}
	type flatUnit struct {
		Package, Test string
		Ran           []flatKey
		Failed        bool
		Elapsed, CPU  time.Duration
	}
	type nestUnit struct {
		Package, Test string
		Ran           map[string]map[string][][2]int // file -> function -> statement numbers [from, to)
		Zero          map[string]map[string][][2]int `json:",omitempty"` // blocks with no statement: [number, rank]
		Failed        bool
		Elapsed, CPU  time.Duration
	}
	var flat []flatUnit
	var nest []nestUnit
	var lineBlocks, flatKeys, nestRanges, unmatched int
	var tKey, tResolve time.Duration
	for _, u := range m.Units {
		fu := flatUnit{Package: u.Package, Test: u.Test, Failed: u.Failed, Elapsed: u.Elapsed, CPU: u.CPU}
		nu := nestUnit{Package: u.Package, Test: u.Test, Failed: u.Failed, Elapsed: u.Elapsed, CPU: u.CPU, Ran: map[string]map[string][][2]int{}}
		lineBlocks += len(u.Ran)
		byFile := ranByFile(u)
		for _, file := range sortedKeys(byFile) {
			fb := tb[file]
			if fb == nil || fb.Err != nil {
				continue
			}
			for _, b := range byFile[file] {
				if i := slices.Index(fb.Blocks, b); i >= 0 {
					k := fb.Keys[i]
					fu.Ran = append(fu.Ran, flatKey{file, k.Func, k.Ord, k.N, k.Z})
				}
			}
		}
		start := time.Now()
		ks, n := keysOfUnit(u, tb)
		tKey += time.Since(start)
		unmatched += n
		start = time.Now()
		for file, keys := range ks {
			_, _, _ = resolve(keys, tb[file], true)
		}
		tResolve += time.Since(start)
		for file, keys := range ks {
			ords, zeros := map[string][]int{}, map[string][][2]int{}
			for k := range keys {
				if k.Z < 0 {
					ords[k.Func] = append(ords[k.Func], k.Ord)
				} else {
					zeros[k.Func] = append(zeros[k.Func], [2]int{k.Ord, k.Z})
				}
			}
			for fn, o := range ords {
				if nu.Ran[file] == nil {
					nu.Ran[file] = map[string][][2]int{}
				}
				nu.Ran[file][fn] = ranges(o)
				nestRanges += len(nu.Ran[file][fn])
			}
			for fn, z := range zeros {
				if nu.Zero == nil {
					nu.Zero = map[string]map[string][][2]int{}
				}
				if nu.Zero[file] == nil {
					nu.Zero[file] = map[string][][2]int{}
				}
				slices.SortFunc(z, func(a, b [2]int) int { return 10*(a[0]-b[0]) + a[1] - b[1] })
				nu.Zero[file][fn] = z
				nestRanges += len(z)
			}
		}
		flatKeys += len(fu.Ran)
		flat, nest = append(flat, fu), append(nest, nu)
	}
	lines, _ := json.Marshal(toLang(m, func(lang.UnitID) bool { return true }))
	fl, _ := json.Marshal(struct {
		Units    []flatUnit
		Unseen   []string
		Packages map[string]string
	}{flat, m.Unseen, m.Packages})
	ne, _ := json.Marshal(struct {
		Units    []nestUnit
		Unseen   []string
		Packages map[string]string
	}{nest, m.Unseen, m.Packages})
	fmt.Printf("units %d, files they ran %d, ran blocks not in the tool's list %d\n", len(m.Units), len(files), unmatched)
	fmt.Printf("map with line blocks (todd's JSON):          %d entries, %d bytes, gzip %d\n", lineBlocks, len(lines), gz(lines))
	fmt.Printf("map with keys, one per block (flat):         %d entries, %d bytes, gzip %d\n", flatKeys, len(fl), gz(fl))
	fmt.Printf("map with keys, per file and function, runs:  %d entries, %d bytes, gzip %d\n", nestRanges, len(ne), gz(ne))
	fmt.Printf("block lists by the cover tool, %d files, four at a time: %s\n", len(files), tTool.Round(time.Millisecond))
	fmt.Printf("go/ast analysis of the same files (function keys, 2a): %s; todd's Shape of the same files: %s\n", tAst.Round(time.Millisecond), tShape.Round(time.Millisecond))
	fmt.Printf("line blocks -> keys, all units: %s; keys -> blocks of the tree, all units: %s\n", tKey.Round(time.Millisecond), tResolve.Round(time.Millisecond))
	return nil
}

// The fixture of #214's spike 1.
const pick = "package calc\n\nfunc Pick(a, b int) int {\n\tif a > b {\n\t\treturn a\n\t}\n\treturn b\n}\n"

const pickTest = "package calc\n\nimport \"testing\"\n\nfunc TestPick(t *testing.T) {\n\tif Pick(0, 1) != 1 {\n\t\tt.Fatal(\"Pick\")\n\t}\n}\n"

// pickRun runs TestPick against src and returns the blocks of calc.go it ran.
func pickRun(dir, src string) ([]CBlock, error) {
	for name, text := range map[string]string{"go.mod": "module spike/calc\n\ngo 1.26\n", "calc.go": src, "calc_test.go": pickTest} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			return nil, err
		}
	}
	prof := filepath.Join(dir, "p.out")
	cmd := exec.Command("go", "test", "-count=1", "-run", "^TestPick$", "-coverprofile="+prof, ".")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go test: %w\n%s", err, out)
	}
	by, err := profileBlocks([]string{prof}, true)
	if err != nil {
		return nil, err
	}
	return by["spike/calc/calc.go"], nil
}

func fileBlocksOf(src []byte) (*FileBlocks, error) {
	in, err := analyze(src, false)
	if err != nil {
		return nil, err
	}
	bs, err := toolBlocks(in.Src, true)
	if err != nil {
		return nil, err
	}
	return &FileBlocks{Info: in, Blocks: bs, Keys: in.keys(bs)}, nil
}

func pickUnit(bs []CBlock) lang.Unit {
	u := lang.Unit{Package: "spike/calc", Test: "TestPick"}
	for _, b := range bs {
		u.Ran = append(u.Ran, lang.Block{File: "calc.go", From: b.From.Line, To: b.To.Line})
	}
	return u
}

// pickLines: each statement start line with + (a unit ran it, by todd's
// Covering) or -, todd's Unrun, and the lines of todd's RanBy.
func pickLines(u lang.Unit, stmts map[int]int) (cover string, unrun []int, ranBy []int) {
	starts := map[int]bool{}
	for _, s := range stmts {
		starts[s] = true
	}
	var parts []string
	for _, l := range slices.Sorted(maps.Keys(starts)) {
		mark := "-"
		if len(covcache.Covering([]lang.Unit{u}, lang.Mutant{File: "calc.go", Line: l})) > 0 {
			mark = "+"
		}
		parts = append(parts, strconv.Itoa(l)+mark)
	}
	return strings.Join(parts, " "), covcache.Unrun([]lang.Unit{u}, "calc.go", nil, stmts), slices.Sorted(maps.Keys(covcache.RanBy([]lang.Unit{u}, "spike/calc", nil)["calc.go"]))
}

// m5: the fixture of #214's spike 1 with layout-only edits. The map of the
// unchanged file, carried over without a run in four ways, against a fresh
// run of the edited file.
func m5(_ []string) error {
	dir, err := os.MkdirTemp("", "spike-pick-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	variants := []struct{ name, src string }{
		{"unchanged", pick},
		{"comment below the function", pick + "\n// a comment below\n"},
		{"comment above the function", strings.Replace(pick, "func Pick", "// Pick picks.\nfunc Pick", 1)},
		{"comment inside, before the if", strings.Replace(pick, "\tif a > b {", "\t// a comment\n\tif a > b {", 1)},
		{"comment inside the if's block", strings.Replace(pick, "\t\treturn a", "\t\t// a comment\n\t\treturn a", 1)},
		{"comment inside, between the if and return b", strings.Replace(pick, "\t}\n\treturn b", "\t}\n\t// a comment\n\treturn b", 1)},
		{"blank line inside, between the if and return b", strings.Replace(pick, "\t}\n\treturn b", "\t}\n\n\treturn b", 1)},
		{"the if on one line", strings.Replace(pick, "\tif a > b {\n\t\treturn a\n\t}\n", "\tif a > b { return a }\n", 1)},
	}
	ran0, err := pickRun(dir, pick)
	if err != nil {
		return err
	}
	fb0, err := fileBlocksOf([]byte(pick))
	if err != nil {
		return err
	}
	keys0, unmatched := keysOf(ran0, fb0)
	shape0, err := (golang.Go{}).Shape([]byte(pick))
	if err != nil {
		return err
	}
	fmt.Printf("unchanged file: block list %v, ran %v, keys %v, ran blocks not in the list %d\n", fb0.Blocks, ran0, sortedOKeys(keys0), unmatched)
	fmt.Println("| variant | Body same, Layout same | candidate | start lines (+ run, - not) | Unrun | RanBy lines | as fresh |")
	fmt.Println("|---|---|---|---|---|---|---|")
	wrong := map[string]int{}
	for _, v := range variants {
		fresh, err := pickRun(dir, v.src)
		if err != nil {
			return fmt.Errorf("%s: %w", v.name, err)
		}
		fb, err := fileBlocksOf([]byte(v.src))
		if err != nil {
			return fmt.Errorf("%s: %w", v.name, err)
		}
		shape, err := (golang.Go{}).Shape([]byte(v.src))
		if err != nil {
			return err
		}
		stmts, err := (golang.Go{}).StatementLines([]byte(v.src))
		if err != nil {
			return err
		}
		byKeys, _, _ := resolve(keys0, fb, true)
		moved := covcache.Moved(lang.CoverageMap{Units: []lang.Unit{pickUnit(ran0)}},
			covcache.Tree{Shapes: map[string]lang.Shape{"calc.go": shape0}}, covcache.Tree{Shapes: map[string]lang.Shape{"calc.go": shape}})
		same := fmt.Sprintf("%v, %v", shape0.Funcs["Pick"].Body == shape.Funcs["Pick"].Body, shape0.Funcs["Pick"].Layout == shape.Funcs["Pick"].Layout)
		wantCover, wantUnrun, wantRan := pickLines(pickUnit(fresh), stmts)
		for _, c := range []struct {
			name string
			u    lang.Unit
		}{{"fresh run", pickUnit(fresh)}, {"keys, no run (option 2)", pickUnit(byKeys)}, {"covcache.Moved, no run", moved.Units[0]}, {"old lines as they are", pickUnit(ran0)}} {
			cover, unrun, ranBy := pickLines(c.u, stmts)
			ok := cover == wantCover && slices.Equal(unrun, wantUnrun) && slices.Equal(ranBy, wantRan)
			if !ok {
				wrong[c.name]++
			}
			fmt.Printf("| %s | %s | %s | %s | %v | %v | %v |\n", v.name, same, c.name, cover, unrun, ranBy, ok)
		}
	}
	fmt.Printf("variants %d; candidates that differ from the fresh run: %v\n", len(variants), wrong)
	return nil
}

func sortedOKeys(keys map[OKey]bool) []string {
	var out []string
	for k := range keys {
		out = append(out, fmt.Sprintf("%s#%d/%d", k.Func, k.Ord, k.Z))
	}
	sort.Strings(out)
	return out
}
