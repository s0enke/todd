package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// OKey is one entry of a unit's map by option 2: a statement of a function
// by its number (Z -1), or a block with no statement by its Key.
type OKey struct {
	Func   string
	Ord, Z int
}

// keysOf are the keys of the blocks a unit ran in a file, through the
// file's block list; unmatched: ran blocks the list does not have.
func keysOf(ran []CBlock, fb *FileBlocks) (keys map[OKey]bool, unmatched int) {
	keys = map[OKey]bool{}
	if fb == nil || fb.Err != nil {
		return keys, len(ran)
	}
	for _, b := range ran {
		i, ok := slices.BinarySearchFunc(fb.Blocks, b, func(a, b CBlock) int {
			if a == b {
				return 0
			}
			if a.From.before(b.From) || a.From == b.From && (a.To.before(b.To) || a.To == b.To && a.N < b.N) {
				return -1
			}
			return 1
		})
		if !ok {
			unmatched++
			continue
		}
		k := fb.Keys[i]
		if k.N == 0 {
			keys[OKey{k.Func, k.Ord, k.Z}] = true
		}
		for o := k.Ord; o < k.Ord+k.N; o++ {
			keys[OKey{k.Func, o, -1}] = true
		}
	}
	return keys, unmatched
}

// resolve are the blocks of a file's block list that keys name. partial:
// blocks with only some of their statements in keys (taken as run).
func resolve(keys map[OKey]bool, fb *FileBlocks, zeros bool) (blocks []CBlock, partial, matched int) {
	if fb == nil || fb.Err != nil {
		return nil, 0, 0
	}
	for i, b := range fb.Blocks {
		k := fb.Keys[i]
		if k.N == 0 {
			if keys[OKey{k.Func, k.Ord, k.Z}] {
				matched++
				if zeros {
					blocks = append(blocks, b)
				}
			}
			continue
		}
		hit := 0
		for o := k.Ord; o < k.Ord+k.N; o++ {
			if keys[OKey{k.Func, o, -1}] {
				hit++
			}
		}
		matched += hit
		if hit > 0 {
			blocks = append(blocks, b)
			if hit < k.N {
				partial++
			}
		}
	}
	return blocks, partial, matched
}

type unitKeys map[string]map[OKey]bool // file -> keys

func ranByFile(u xUnit) map[string][]CBlock {
	out := map[string][]CBlock{}
	for _, b := range u.Ran {
		out[b.File] = append(out[b.File], b.cblock())
	}
	return out
}

func keysOfUnit(u xUnit, tb map[string]*FileBlocks) (unitKeys, int) {
	out, unmatched := unitKeys{}, 0
	for file, ran := range ranByFile(u) {
		keys, n := keysOf(ran, tb[file])
		out[file], unmatched = keys, unmatched+n
	}
	return out, unmatched
}

func lineSet(u xUnit) map[lang.Block]bool {
	out := map[lang.Block]bool{}
	for _, b := range u.Ran {
		out[lang.Block{File: b.File, From: b.From, To: b.To}] = true
	}
	return out
}

func blockSet(u lang.Unit) map[lang.Block]bool {
	out := map[lang.Block]bool{}
	for _, b := range u.Ran {
		out[b] = true
	}
	return out
}

func toLang(m xMap, keep func(lang.UnitID) bool) lang.CoverageMap {
	out := lang.CoverageMap{Unseen: m.Unseen, Packages: m.Packages}
	for _, u := range m.Units {
		if !keep(lang.UnitID{u.Package, u.Test}) {
			continue
		}
		lu := lang.Unit{Package: u.Package, Test: u.Test, Failed: u.Failed, Elapsed: u.Elapsed, CPU: u.CPU}
		for _, b := range u.Ran {
			lu.Ran = append(lu.Ran, lang.Block{File: b.File, From: b.From, To: b.To})
		}
		out.Units = append(out.Units, lu)
	}
	return out
}

// perFile are the units with only their blocks in each file.
func perFile(units []lang.Unit) map[string][]lang.Unit {
	out := map[string][]lang.Unit{}
	for _, u := range units {
		by := map[string][]lang.Block{}
		for _, b := range u.Ran {
			by[b.File] = append(by[b.File], b)
		}
		for file, ran := range by {
			v := u
			v.Ran = ran
			out[file] = append(out[file], v)
		}
	}
	return out
}

func ids(units []lang.Unit) string {
	var out []string
	for _, u := range units {
		out = append(out, u.Package+" "+u.Test)
	}
	sort.Strings(out)
	return strings.Join(slices.Compact(out), "\n")
}

type noVCS struct{}

func (noVCS) IgnoredBy(root, patterns string) map[string]bool { return map[string]bool{} }

func index(m xMap) map[lang.UnitID]xUnit {
	out := map[lang.UnitID]xUnit{}
	for _, u := range m.Units {
		out[lang.UnitID{u.Package, u.Test}] = u
	}
	return out
}

// m2 T0 T1 K0 K0B K1 PERTURBED: stability. K0 and K0B are two runs of the
// helper on T0, K1 a fresh run on T1 = T0 with layout-only edits.
func m2(args []string) error {
	root0, root1 := args[0], args[1]
	var maps [3]xMap
	for i := range maps {
		var err error
		if maps[i], err = loadMap(args[2+i]); err != nil {
			return err
		}
	}
	k0, k0b, k1 := maps[0], maps[1], maps[2]
	var perturbed []Perturbed
	b, err := os.ReadFile(args[5])
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &perturbed); err != nil {
		return err
	}
	edited := map[string]bool{}
	for _, p := range perturbed {
		edited[p.File] = true
	}
	fileSet := map[string]bool{}
	for _, m := range maps {
		for _, u := range m.Units {
			for _, b := range u.Ran {
				fileSet[b.File] = true
			}
		}
	}
	files := sortedKeys(fileSet)
	start := time.Now()
	tb0 := treeBlocks(root0, files)
	t0 := time.Since(start)
	tb1 := treeBlocks(root1, files)
	failed := 0
	for _, tb := range []map[string]*FileBlocks{tb0, tb1} {
		for f, fb := range tb {
			if fb.Err != nil {
				failed++
				fmt.Println("BLOCK LIST FAILED", f, fb.Err)
			}
		}
	}
	fmt.Printf("files in the maps %d (edited in T1: %d); block lists by the cover tool: %s for T0, failed %d\n", len(files), len(edited), t0.Round(time.Millisecond), failed)

	// Control: two runs on T0.
	i0, i0b, i1 := index(k0), index(k0b), index(k1)
	unstable := map[lang.UnitID]bool{}
	var onlyOne, linesDiffer, keysDiffer, unmatched0, failedUnits int
	keys0 := map[lang.UnitID]unitKeys{}
	for id, u := range i0 {
		ks, n := keysOfUnit(u, tb0)
		keys0[id], unmatched0 = ks, unmatched0+n
		v, ok := i0b[id]
		if !ok {
			onlyOne++
			unstable[id] = true
			continue
		}
		ksb, _ := keysOfUnit(v, tb0)
		if !reflect.DeepEqual(lineSet(u), lineSet(v)) {
			linesDiffer++
			unstable[id] = true
		}
		if !reflect.DeepEqual(ks, ksb) {
			keysDiffer++
			unstable[id] = true
		}
		if u.Failed || v.Failed {
			failedUnits++
			unstable[id] = true
		}
	}
	for id := range i0b {
		if _, ok := i0[id]; !ok {
			onlyOne++
		}
	}
	fmt.Printf("control K0 vs K0': units %d and %d, in one run only %d, line blocks differ %d, keys differ %d, failed %d -> excluded %d\n", len(i0), len(i0b), onlyOne, linesDiffer, keysDiffer, failedUnits, len(unstable))
	fmt.Printf("K0 ran blocks not in T0's tool block list: %d\n", unmatched0)

	// Keys T0 vs T1, and the lines.
	ex := examples{}
	var both, keysEq, linesEq, unmatched1, missing1 int
	keep := func(id lang.UnitID) bool {
		_, ok := i1[id]
		return ok && !unstable[id] && !i1[id].Failed
	}
	for id, u := range i0 {
		if unstable[id] {
			continue
		}
		v, ok := i1[id]
		if !ok {
			missing1++
			continue
		}
		if v.Failed {
			continue
		}
		both++
		ks1, n := keysOfUnit(v, tb1)
		unmatched1 += n
		if reflect.DeepEqual(keys0[id], ks1) {
			keysEq++
		} else {
			ex.add("keys differ T0/T1", "%s %s: %s", id[0], id[1], firstDiff(keys0[id], ks1))
		}
		if reflect.DeepEqual(lineSet(u), lineSet(v)) {
			linesEq++
		}
	}
	fmt.Printf("units compared T0/T1: %d (not in K1: %d); K1 ran blocks not in T1's tool block list: %d\n", both, missing1, unmatched1)
	fmt.Printf("per unit, option-2 keys of K0 == keys of fresh K1: %d equal, %d differ\n", keysEq, both-keysEq)
	fmt.Printf("per unit, K0's line blocks as they are == K1's: %d equal, %d differ\n", linesEq, both-linesEq)

	// Moved, by todd's own code.
	tree0, err := covcache.Scan(noVCS{}, root0, golang.Go{})
	if err != nil {
		return err
	}
	tree1, err := covcache.Scan(noVCS{}, root1, golang.Go{})
	if err != nil {
		return err
	}
	m0, m1 := toLang(k0, keep), toLang(k1, keep)
	moved := covcache.Moved(m0, tree0, tree1)
	fresh := map[lang.UnitID]lang.Unit{}
	for _, u := range m1.Units {
		fresh[lang.UnitID{u.Package, u.Test}] = u
	}
	wrongUnits, wrongBlocks, allBlocks := 0, 0, 0
	for _, u := range moved.Units {
		a, b := blockSet(u), blockSet(fresh[lang.UnitID{u.Package, u.Test}])
		n := 0
		for k := range a {
			if !b[k] {
				n++
			}
		}
		for k := range b {
			if !a[k] {
				n++
			}
		}
		allBlocks += len(b)
		wrongBlocks += n
		if n > 0 {
			wrongUnits++
		}
	}
	fmt.Printf("covcache.Moved(K0, T0, T1) vs fresh K1: units %d, with a wrong block %d; blocks wrong (missing or extra) %d of %d\n", len(moved.Units), wrongUnits, wrongBlocks, allBlocks)

	// Keys of K0 resolved on T1's block list.
	var resolved, noZero lang.CoverageMap
	resolved.Packages, noZero.Packages = k0.Packages, k0.Packages
	var partial, lost, unitsEq, unitsDiff int
	for _, u := range m0.Units {
		id := lang.UnitID{u.Package, u.Test}
		r, z := u, u
		r.Ran, z.Ran = nil, nil
		for _, file := range sortedKeys(keys0[id]) {
			keys := keys0[id][file]
			bs, p, matched := resolve(keys, tb1[file], true)
			partial += p
			lost += len(keys) - matched
			for _, b := range bs {
				r.Ran = append(r.Ran, lang.Block{File: file, From: b.From.Line, To: b.To.Line})
				if b.N > 0 {
					z.Ran = append(z.Ran, lang.Block{File: file, From: b.From.Line, To: b.To.Line})
				}
			}
		}
		resolved.Units, noZero.Units = append(resolved.Units, r), append(noZero.Units, z)
		if reflect.DeepEqual(blockSet(r), blockSet(fresh[id])) {
			unitsEq++
		} else {
			unitsDiff++
			ex.add("resolved blocks differ from fresh K1", "%s %s", id[0], id[1])
		}
	}
	fmt.Printf("K0's keys resolved on T1's block list vs fresh K1: units equal %d, differ %d; T1 blocks named in part %d; keys T1 has no block for %d\n", unitsEq, unitsDiff, partial, lost)

	// Per statement start line of T1, through todd's Covering.
	cands := []struct {
		name string
		m    lang.CoverageMap
	}{{"keys (option 2)", resolved}, {"keys, no-statement blocks dropped", noZero}, {"covcache.Moved (today)", moved}, {"K0's lines as they are", m0}}
	freshBy := perFile(m1.Units)
	stmtsOf := map[string]map[int]int{}
	for _, file := range files {
		src, err := os.ReadFile(filepath.Join(root1, file))
		if err != nil {
			continue
		}
		if lines, err := (golang.Go{}).StatementLines(src); err == nil {
			stmtsOf[file] = lines
		}
	}
	for _, c := range cands {
		by := perFile(c.m.Units)
		var lines, same, linesEdited, sameEdited, unrunSame, unrunFiles, missed, extra int
		for _, file := range files {
			starts := map[int]bool{}
			for _, s := range stmtsOf[file] {
				starts[s] = true
			}
			for line := range starts {
				mu := lang.Mutant{File: file, Line: line}
				a, b := ids(covcache.Covering(by[file], mu)), ids(covcache.Covering(freshBy[file], mu))
				lines++
				if edited[file] {
					linesEdited++
				}
				if a == b {
					same++
					if edited[file] {
						sameEdited++
					}
					continue
				}
				if a == "" {
					missed++ // the line would count as run by no test
				}
				if b == "" {
					extra++
				}
				ex.add("statement line with other units: "+c.name, "%s:%d", file, line)
			}
			unrunFiles++
			if slices.Equal(covcache.Unrun(by[file], file, nil, stmtsOf[file]), covcache.Unrun(freshBy[file], file, nil, stmtsOf[file])) {
				unrunSame++
			}
		}
		pkgs, pkgsSame := 0, 0
		for _, pkg := range sortedKeys(k0.Packages) {
			a, b := covcache.RanBy(c.m.Units, pkg, nil), covcache.RanBy(m1.Units, pkg, nil)
			if len(a) == 0 && len(b) == 0 {
				continue
			}
			pkgs++
			if reflect.DeepEqual(a, b) {
				pkgsSame++
			}
		}
		fmt.Printf("%-36s statement start lines of T1: %d, Covering == fresh: %d, differs: %d (in edited files %d of %d; no unit where fresh has some: %d; some where fresh has none: %d); Unrun equal in %d of %d files; RanBy equal for %d of %d packages\n",
			c.name+":", lines, same, lines-same, linesEdited-sameEdited, linesEdited, missed, extra, unrunSame, unrunFiles, pkgsSame, pkgs)
	}

	// The reruns #1648's Layout rule asks for, which option 2 would not need.
	var total, totalCPU time.Duration
	for _, u := range m0.Units {
		total, totalCPU = total+u.Elapsed, totalCPU+u.CPU
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("covcache.StaleBy panicked:", r)
			}
		}()
		asked := 0 // the spike has no adapter to answer for standing lines: no line stands for another
		standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
			asked += len(lines)
			return map[lang.Line]lang.Stand{}, nil
		}
		stale, by, all := covcache.StaleBy(covcache.Cache{Tree: tree0, Map: m0}, tree1, root1, standing)
		fmt.Printf("covcache.StaleBy asked for the standing of %d lines (answered: none)\n", asked)
		seen := map[lang.UnitID]bool{}
		var el, cpu time.Duration
		for _, s := range stale {
			for _, u := range m0.Units {
				id := lang.UnitID{u.Package, u.Test}
				if u.Package == s.Package && (s.Test == "" || s.Test == u.Test) && !seen[id] {
					seen[id] = true
					el, cpu = el+u.Elapsed, cpu+u.CPU
				}
			}
		}
		fmt.Printf("covcache.StaleBy(K0 on T0, T1): all=%v, causes %v, stale units %d of %d, their Elapsed %s of %s, CPU %s of %s\n", all, by, len(seen), len(m0.Units), el.Round(time.Millisecond), total.Round(time.Millisecond), cpu.Round(time.Millisecond), totalCPU.Round(time.Millisecond))
	}()
	type cost struct {
		units int
		el    time.Duration
	}
	var costs []cost
	by0 := perFile(m0.Units)
	for _, p := range perturbed {
		f, ok := tree0.Shapes[p.File].Funcs[p.Func]
		if !ok {
			continue
		}
		var c cost
		for _, u := range by0[p.File] {
			for _, b := range u.Ran {
				if f.From <= b.From && b.To <= f.To {
					full := i0[lang.UnitID{u.Package, u.Test}]
					c.units++
					c.el += full.Elapsed
					break
				}
			}
		}
		costs = append(costs, c)
	}
	sort.Slice(costs, func(i, j int) bool { return costs[i].units < costs[j].units })
	if n := len(costs); n > 0 {
		reached := 0
		var sum cost
		for _, c := range costs {
			if c.units > 0 {
				reached++
			}
			sum.units, sum.el = sum.units+c.units, sum.el+c.el
		}
		fmt.Printf("one layout edit in one function, units stale by #1648 (a block of theirs lies in it): functions %d, reached by a unit %d; units median %d, mean %.1f, p90 %d, max %d; summed Elapsed median %s, mean %s, max %s\n",
			n, reached, costs[n/2].units, float64(sum.units)/float64(n), costs[n*9/10].units, costs[n-1].units, costs[n/2].el.Round(time.Millisecond), (sum.el / time.Duration(n)).Round(time.Millisecond), maxEl(costs, func(c cost) time.Duration { return c.el }).Round(time.Millisecond))
	}
	ex.print()
	return nil
}

func maxEl[T any](xs []T, f func(T) time.Duration) time.Duration {
	var out time.Duration
	for _, x := range xs {
		out = max(out, f(x))
	}
	return out
}

func firstDiff(a, b unitKeys) string {
	for _, file := range sortedKeys(a) {
		for k := range a[file] {
			if !b[file][k] {
				return fmt.Sprintf("%s %s #%d (z %d) only in T0", file, k.Func, k.Ord, k.Z)
			}
		}
	}
	for _, file := range sortedKeys(b) {
		for k := range b[file] {
			if !a[file][k] {
				return fmt.Sprintf("%s %s #%d (z %d) only in T1", file, k.Func, k.Ord, k.Z)
			}
		}
	}
	return "?"
}
