package todd_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// The stateful property test (#1388): seeded sequences of toy edits played
// through check.Check, the tree following each verdict as the hook's would,
// with todd's stored state checked against a from-scratch oracle after
// every step. Seeds find, scenarios pin: a sequence this test finds
// becomes a corpus scenario. The seeds are fixed, so base and head play
// the same sequences (#1396); TODD_PROPERTY_SEEDS=<n> plays n of them, for
// a longer run.

// propertySeeds are the sequences CI plays: about a minute.
var propertySeeds = []uint64{1, 2, 3, 4, 5, 6}

// propertySteps is the length of each sequence.
const propertySteps = 5

// propertyFiles are the project every sequence starts from, committed and
// recorded as the last green: two early-return guards, tests that pin
// them, a test that passes through the first one, and an unused function
// to break the build of.
var propertyFiles = map[string]string{
	"fee.toy":      "fee() {\n\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n\tif [ \"$1\" -lt 10 ]; then\n\t\techo 1\n\t\treturn\n\tfi\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n",
	"fee_test.toy": ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\ntest_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\ntest_fee_min() {\n\t[ \"$(fee 5)\" = 1 ]\n}\ntest_fee_any() {\n\t[ -n \"$(fee 200)\" ]\n}\n",
	"calc.toy":     "calc() {\n\techo 42\n}\n",
}

// propertyOp is one operation of a sequence: an edit of file, old to new,
// judged by the check, or a change git makes, which no check judges.
type propertyOp struct {
	name     string
	file     string
	old, new string
	git      [][]string
}

var propertyOps = []propertyOp{
	{name: "delete the high guard", file: "fee.toy", old: "\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n"},
	{name: "delete the low guard", file: "fee.toy", old: "\tif [ \"$1\" -lt 10 ]; then\n\t\techo 1\n\t\treturn\n\tfi\n"},
	{name: "delete test_fee_free", file: "fee_test.toy", old: "test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"},
	{name: "delete test_fee_min", file: "fee_test.toy", old: "test_fee_min() {\n\t[ \"$(fee 5)\" = 1 ]\n}\n"},
	{name: "add test_fee_mid", file: "fee_test.toy", old: "test_fee_any() {", new: "test_fee_mid() {\n\t[ \"$(fee 20)\" = 2 ]\n}\ntest_fee_any() {"},
	{name: "refactor base", file: "fee.toy", old: "\techo $(($1 / 10))\n", new: "\tlocal b=$(($1 / 10))\n\techo $b\n"},
	{name: "refactor base back", file: "fee.toy", old: "\tlocal b=$(($1 / 10))\n\techo $b\n", new: "\techo $(($1 / 10))\n"},
	{name: "break the build of calc", file: "calc.toy", old: "\techo 42\n", new: "\tif true\n\techo 42\n"},
	{name: "build calc again", file: "calc.toy", old: "\tif true\n\techo 42\n", new: "\techo 42\n"},
	{name: "git restores fee.toy", git: [][]string{{"checkout", "HEAD", "--", "fee.toy"}}},
	{name: "git commits the tree", git: [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "step"}}},
}

// Every seed's sequence keeps invariants (a), (b) and (c).
func TestProperty(t *testing.T) {
	seeds := propertySeeds
	if n, err := strconv.Atoi(os.Getenv("TODD_PROPERTY_SEEDS")); err == nil {
		seeds = nil
		for i := range n {
			seeds = append(seeds, uint64(i+1))
		}
	}
	for _, seed := range seeds {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(seed, 0))
			pick := func(ops []propertyOp) propertyOp { return ops[r.IntN(len(ops))] }
			if found := playProperty(t, pick, nil); len(found) > 0 {
				t.Errorf("seed %d:\n%s", seed, strings.Join(found, "\n"))
			}
		})
	}
}

// The oracle sees a map that under-lists a test's lines: a stored unit that
// lost a line it runs, as #1386's first head saved one, breaks (a).
func TestPropertyFindsAnUnderListedMap(t *testing.T) {
	script := []string{"delete the high guard", "delete test_fee_free"}
	i := 0
	pick := func(ops []propertyOp) propertyOp {
		j := slices.IndexFunc(ops, func(o propertyOp) bool { return o.name == script[min(i, len(script)-1)] })
		i++
		return ops[max(j, 0)]
	}
	dropLine := func(root string) {
		m, ok := covcache.Read[covcache.Cache](root, "last-green-map.json")
		if !ok {
			return
		}
		for k, u := range m.Map.Units {
			if u.Test != "test_fee_any" {
				continue
			}
			for j := len(u.Ran) - 1; j >= 0; j-- {
				if u.Ran[j].File == "fee.toy" {
					m.Map.Units[k].Ran = slices.Delete(slices.Clone(u.Ran), j, j+1)
					break
				}
			}
		}
		_ = covcache.Write(root, "last-green-map.json", m)
	}

	found := playProperty(t, pick, dropLine)

	if !slices.ContainsFunc(found, func(s string) bool {
		return strings.HasPrefix(s, "(a) delete the high guard / delete test_fee_free: test_fee_any runs fee.toy:")
	}) {
		t.Errorf("got %q, want (a) to find test_fee_any's dropped fee.toy line after the removal's end", found)
	}
}

// playProperty plays propertySteps operations, each picked by pick from
// those that apply to the tree, on a fresh repo of propertyFiles, and
// returns each invariant it finds broken. inject, if set, changes todd's
// stored state after each allowed step, before the invariants read it.
func playProperty(t *testing.T, pick func([]propertyOp) propertyOp, inject func(root string)) (found []string) {
	t.Helper()
	freshCaches(t)
	l := toy.Toy{}
	root := gitRepo(t, propertyFiles)
	rec, _ := base.Next(l, base.Record{}, propertyFiles, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, rec); err != nil {
		t.Fatal(err)
	}
	var did []string
	for range propertySteps {
		op := pick(applicable(t, root))
		did = append(did, op.name)
		at := strings.Join(did, " / ")
		if op.git != nil {
			for _, args := range op.git {
				git(t, root, args...)
			}
			continue
		}
		content := applyOp(t, root, op)
		want := oracleVerdict(t, l, root, op.file, content)
		snap := snapCaches(t, root)
		got := check.Check(l, runner.LoadConfig(), root, op.file, content)
		// (c) The verdict with the stored maps, detections and outcomes equals the verdict with them wiped and recomputed; the record stays (ADR 0011).
		if got.Verdict != want.Verdict || got.Cause != want.Cause {
			found = append(found, fmt.Sprintf("(c) %s: got %s %q, with the derived state wiped %s %q", at, got.Verdict, got.Cause, want.Verdict, want.Cause))
			diagWipes(t, l, root, snap, op.file, content, at)
		}
		if got.Verdict != "allow" {
			continue
		}
		write(t, filepath.Join(root, op.file), content)
		if inject != nil {
			inject(root)
		}
		for _, f := range underListed(t, l, root) {
			found = append(found, "(a) "+at+": "+f)
		}
		for _, f := range offRecord(t, l, root) {
			found = append(found, "(b) "+at+": "+f)
		}
	}
	return found
}

// applicable are the operations that change the tree at root.
func applicable(t *testing.T, root string) []propertyOp {
	t.Helper()
	var ops []propertyOp
	for _, op := range propertyOps {
		if op.git != nil {
			if op.name == "git restores fee.toy" && exec.Command("git", "-C", root, "diff", "--quiet", "HEAD", "--", "fee.toy").Run() == nil {
				continue
			}
			ops = append(ops, op)
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, op.file))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(b), op.old) == 1 {
			ops = append(ops, op)
		}
	}
	return ops
}

// applyOp is the content of op's file after op, not written.
func applyOp(t *testing.T, root string, op propertyOp) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, op.file))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Replace(string(b), op.old, op.new, 1)
}

// freshCaches points every cache todd keeps (the project's maps and
// record, the outcomes store) at new empty dirs for the rest of t.
func freshCaches(t *testing.T) {
	t.Helper()
	for _, k := range []string{"HOME", "XDG_CACHE_HOME", "TODD_CACHE"} {
		t.Setenv(k, t.TempDir())
	}
}

// fromScratch is a copy of root at a new path, with new empty caches and
// root's record copied in (ADR 0011: the record is state, the rest is
// derived). It runs f on the copy and puts the caches back.
func fromScratch(t *testing.T, root string, f func(clone string)) {
	t.Helper()
	state := map[string]json.RawMessage{}
	// The last green's map is part of the record (ADR 0011): kept, never rebuilt.
	for _, name := range []string{"last-green.json", "last-green-map.json", "t0.json", "skipbase.json"} {
		if raw, ok := covcache.Read[json.RawMessage](root, name); ok {
			state[name] = raw
		}
	}
	clone := t.TempDir()
	if err := os.CopyFS(clone, os.DirFS(root)); err != nil {
		t.Fatal(err)
	}
	was := map[string]string{}
	for _, k := range []string{"HOME", "XDG_CACHE_HOME", "TODD_CACHE"} {
		was[k] = os.Getenv(k)
		if err := os.Setenv(k, t.TempDir()); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for k, v := range was {
			_ = os.Setenv(k, v)
		}
	}()
	for name, raw := range state {
		if err := covcache.Write(clone, name, raw); err != nil {
			t.Fatal(err)
		}
	}
	f(clone)
}

// oracleVerdict is the check's verdict on file with content at root,
// recomputed from scratch.
func oracleVerdict(t *testing.T, l lang.Language, root, file, content string) (v judge.Verdict) {
	t.Helper()
	fromScratch(t, root, func(clone string) {
		v = check.Check(l, runner.LoadConfig(), clone, file, content)
	})
	return v
}

// underListed checks (a): on a tree it claims, the stored map lists, for each test unchanged since it, every production line the test runs now.
func underListed(t *testing.T, l lang.Language, root string) (found []string) {
	t.Helper()
	m, ok := base.Map(root)
	if !ok {
		return nil
	}
	now, err := covcache.Scan(root, l)
	if err != nil {
		t.Fatal(err)
	}
	if !sameProduction(l, m.Tree.Files, now.Files) {
		return nil
	}
	var fresh lang.CoverageMap
	fromScratch(t, root, func(clone string) {
		var problem string
		if fresh, problem = runner.UnitsMap(l, runner.LoadConfig(), clone, nil); problem != "" {
			t.Fatal(problem)
		}
	})
	for _, u := range fresh.Units {
		if !sameTest(m.Tree, now, u.Test) {
			continue
		}
		i := slices.IndexFunc(m.Map.Units, func(s lang.Unit) bool { return s.Package == u.Package && s.Test == u.Test })
		if i < 0 {
			found = append(found, u.Test+" has no unit in the map of its tree")
			continue
		}
		if m.Map.Units[i].Failed {
			continue // counts as running everything
		}
		saved := lines(l, m.Map.Units[i].Ran)
		for _, line := range slices.Sorted(maps.Keys(lines(l, u.Ran))) {
			if !saved[line] {
				found = append(found, fmt.Sprintf("%s runs %s, its stored unit misses it", u.Test, line))
			}
		}
	}
	return found
}

// offRecord checks (b): the stored map's tree holds the record's version of each production file its units ran (lastGreenMap's precondition; test files wait for #1197).
func offRecord(t *testing.T, l lang.Language, root string) (found []string) {
	t.Helper()
	m, ok := base.Map(root)
	rec, recorded := base.Load(root)
	if !ok || !recorded {
		return nil
	}
	ran := map[string]bool{}
	for _, u := range m.Map.Units {
		for _, b := range u.Ran {
			if l.Classify(b.File) == lang.Production {
				ran[b.File] = true
			}
		}
	}
	for _, f := range slices.Sorted(maps.Keys(ran)) {
		if m.Tree.Files[f] != rec.Files[f] {
			found = append(found, "the map holds another version of "+f+" than the record")
		}
	}
	return found
}

// sameProduction says whether a and b (path -> hash) hold the same
// production files.
func sameProduction(l lang.Language, a, b map[string]string) bool {
	for _, x := range []map[string]string{a, b} {
		for f := range x {
			if l.Classify(f) == lang.Production && a[f] != b[f] {
				return false
			}
		}
	}
	return true
}

// sameTest says whether test has the same source, and its file the same
// non-test code, in was and now.
func sameTest(was, now covcache.Tree, test string) bool {
	for f, tf := range now.Tests {
		if src, ok := tf.Tests[test]; ok {
			old, ok := was.Tests[f]
			return ok && old.NonTests == tf.NonTests && old.Tests[test] == src
		}
	}
	return false
}

// lines are the production lines of blocks, as file:line.
func lines(l lang.Language, blocks []lang.Block) map[string]bool {
	s := map[string]bool{}
	for _, b := range blocks {
		if l.Classify(b.File) != lang.Production {
			continue
		}
		for n := b.From; n <= b.To; n++ {
			s[fmt.Sprintf("%s:%d", b.File, n)] = true
		}
	}
	return s
}

// DIAGNOSTIC (throwaway, #1388): the project cache dir and the outcomes
// store of root under the current env.
func diagDirs(root string) (proj, outcomes string) {
	dir, _ := os.UserCacheDir()
	abs, _ := filepath.Abs(root)
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(dir, "todd", hex.EncodeToString(sum[:])), os.Getenv("TODD_CACHE")
}

// snapCaches copies root's project cache dir and outcomes store as they are.
func snapCaches(t *testing.T, root string) string {
	t.Helper()
	snap := t.TempDir()
	proj, outcomes := diagDirs(root)
	_ = os.CopyFS(filepath.Join(snap, "proj"), os.DirFS(proj))
	_ = os.CopyFS(filepath.Join(snap, "outcomes"), os.DirFS(outcomes))
	return snap
}

// diagWipes reruns the check on a copy of root with snap's caches, once
// with nothing wiped and once per entry with only that entry wiped, and
// logs each verdict.
func diagWipes(t *testing.T, l lang.Language, root, snap, file, content, at string) {
	t.Helper()
	entries := []string{"", "outcomes"}
	des, _ := os.ReadDir(filepath.Join(snap, "proj"))
	for _, de := range des {
		entries = append(entries, "proj/"+de.Name())
	}
	for _, skip := range entries {
		clone := t.TempDir()
		if err := os.CopyFS(clone, os.DirFS(root)); err != nil {
			t.Fatal(err)
		}
		was := map[string]string{}
		for _, k := range []string{"HOME", "XDG_CACHE_HOME", "TODD_CACHE"} {
			was[k] = os.Getenv(k)
			_ = os.Setenv(k, t.TempDir())
		}
		proj, outcomes := diagDirs(clone)
		_ = os.CopyFS(proj, os.DirFS(filepath.Join(snap, "proj")))
		if skip == "outcomes" {
			_ = os.RemoveAll(outcomes)
		} else {
			_ = os.RemoveAll(outcomes)
			_ = os.CopyFS(outcomes, os.DirFS(filepath.Join(snap, "outcomes")))
		}
		if strings.HasPrefix(skip, "proj/") {
			_ = os.RemoveAll(filepath.Join(proj, strings.TrimPrefix(skip, "proj/")))
		}
		v := check.Check(l, runner.LoadConfig(), clone, file, content)
		for k, s := range was {
			_ = os.Setenv(k, s)
		}
		t.Logf("DIAG %s: wiped %q: %s %q", at, skip, v.Verdict, v.Cause)
	}
}
