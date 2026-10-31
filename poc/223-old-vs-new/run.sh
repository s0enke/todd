#!/bin/bash
# PoC for #223 (Q71): a test edit that ends red gets a mutant check for the
# tests it touched that still pass. Old versions on the tree before, new
# versions on the tree after; caught before, missed after = lost.
#
# Usage: TODD_EXEC='docker compose run --rm -T go' ./run.sh <empty work dir> [case...]
# Builds the fixtures and the driver in the work dir, then runs the driver
# on each case (default: all) in one container through $TODD_EXEC from the
# work dir (mounted at /w). POC_ARGS passes driver flags (-j N, -limit N,
# -nob, -only KEYS). The todd cases are todd at $rev. The repo is never
# changed.
set -eu
work=$(mkdir -p "$1" && cd "$1" && pwd)
shift
repo=$(cd "$(dirname "$0")/../.." && pwd)
rev=837f221
cd "$work"
rm -rf fx driver && mkdir fx driver
cp "$repo/compose.yaml" .

# calc cases: TestFreeShipping is red (Shipping is not done yet).
calc_prod='package calc

// Price is n items at unit cents, 10% off from 10 items.
func Price(n, unit int) int {
	total := n * unit
	if n >= 10 {
		total -= total / 10
	}
	return total
}

// Shipping is free from 50 euros: not done yet (TestFreeShipping is red).
func Shipping(total int) int {
	return 500
}
'
price='func TestPrice(t *testing.T) {
	if got := Price(2, 300); got != 600 {
		t.Errorf("Price(2, 300) = %d, want 600", got)
	}
	if got := Price(10, 100); got != 900 {
		t.Errorf("Price(10, 100) = %d, want 900", got)
	}
}
'
red='func TestFreeShipping(t *testing.T) {
	if got := Shipping(5000); got != 0 {
		t.Errorf("Shipping(5000) = %d, want 0", got)
	}
}
'
# calc <case> <tests before> <tests after>
calc() {
	for side in before after; do
		d=fx/$1/$side
		mkdir -p "$d/calc"
		printf 'module example.com/fix\n\ngo 1.26\n' >"$d/go.mod"
		printf '%s' "$calc_prod" >"$d/calc/calc.go"
	done
	printf 'package calc\n\nimport "testing"\n\n%s' "$2" >"fx/$1/before/calc/calc_test.go"
	printf 'package calc\n\nimport "testing"\n\n%s' "$3" >"fx/$1/after/calc/calc_test.go"
}
weak=${price/$'\tif got := Price(10, 100); got != 900 {\n\t\tt.Errorf("Price(10, 100) = %d, want 900", got)\n\t}\n'/}
msg=${price//want/expected}
renamed=${price/TestPrice/TestPriceOf}
again=${price/TestPrice/TestPriceAgain}
fixed=${red/want 0/want 500}
fixed=${fixed/!= 0/!= 500}
broken=${price/!= 600/!= 601}
calc s1-weaken "$price
$red" "$weak
$red"
calc s2-delete "$price
$red" "$red"
calc s3-message "$price
$red" "$msg
$red"
calc s4-rename "$price
$red" "$renamed
$red"
calc s5-redundant "$price
$again
$red" "$price
$red"
calc s6-fix-red "$price
$red" "$price
$fixed"
calc s7-new-red "$price
$red" "$broken
$red"

# todd cases, another test of the package red: t1 weakens TestMerge, t2
# deletes TestMoved (internal/covcache), t3 drops the reason check of a
# plumbing test (root package).
for c in t1-weaken t2-delete t3-plumbing; do
	for side in before after; do
		mkdir -p fx/$c/$side
		git -C "$repo" archive "$rev" | tar -x -C fx/$c/$side
		f=internal/covcache/covcache_test.go
		[ $c = t3-plumbing ] && f=plumbing_test.go
		printf '\nfunc TestPocRed(t *testing.T) { t.Fatal("red") }\n' >>fx/$c/$side/$f
	done
done
python3 - <<'EOF'
def edit(p, old, new):
    s = open(p).read()
    assert s.count(old) == 1, p
    open(p, 'w').write(s.replace(old, new))
edit('fx/t1-weaken/after/internal/covcache/covcache_test.go',
     'if !maps.EqualFunc(ran, want, slices.Equal) || len(got.Units) != 2 {',
     'if !maps.EqualFunc(ran, want, slices.Equal) {')
p = 'fx/t2-delete/after/internal/covcache/covcache_test.go'
s = open(p).read()
start = s.index('func TestMoved(')
end = s.index('\n}\n', start) + 3
open(p, 'w').write(s[:start] + s[end:])
edit('fx/t3-plumbing/after/plumbing_test.go',
     '\tif !strings.Contains(got.Reason, "change TestAdd first") {\n'
     '\t\tt.Errorf("reason %q should name TestAdd and say to change it first", got.Reason)\n'
     '\t}\n', '')
EOF

printf 'module poc223\n\ngo 1.26\n' >driver/go.mod
cat >driver/main.go <<'EOF'
// Command poc223 tries the #223 rule (Q71) on one test edit: a before and
// an after tree of one Go module, the edit in one package's tests.
//
//  1. touched: changed tests that pass before and after, deleted tests that
//     passed before (go test -json, top-level tests). New versions: the
//     changed ones, plus tests the edit added that pass (a rename).
//  2. scope: the code the old versions of touched ran (cover profile with
//     -coverpkg=<module>/...).
//  3. mutants: mutago --exec=true over each package in scope, kept if on a
//     covered line.
//  4. per mutant: the new versions on the after tree (A); missed → the
//     package's other tests that pass after (B, unless -nob) and the old
//     versions on the before tree. Caught before, missed after = lost.
//
// Usage: poc223 -before DIR -after DIR -pkg ./calc [-limit N] [-j N] [-nob] [-only KEYS]
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// mutagoRun is golang.mutagoRun (internal/lang/golang/mutation.go) at 837f221.
const mutagoRun = `printf 'json_output: true\nskip_without_test: false\nskip_with_build_tags: false\nenable_mutators: [arithmetic/assignment, arithmetic/base, arithmetic/bitwise, branch/case, branch/else, branch/if, conditional/negated, expression/comparison, expression/logical, expression/remove, loop/break, loop/condition, numbers/decrementer, numbers/incrementer, statement/remove]\n' > .todd-mutago.yaml && GOFLAGS="-trimpath $GOFLAGS" CGO_ENABLED=0 exec go run github.com/quality-gates/mutago/v2/cmd/mutago@v2.10.37 --config=.todd-mutago.yaml "$@"`

type mutant struct {
	ID, File, Mutator, Diff string
	Line                    int
}

type outcome struct {
	M                        mutant
	CaughtA, CaughtB, Before bool
	RanB, RanBefore          bool
	DurA, DurB, DurBefore    time.Duration
	OutBefore                string
}

func main() {
	before := flag.String("before", "", "tree before the edit")
	after := flag.String("after", "", "tree after the edit")
	pkg := flag.String("pkg", "", "package dir of the edited tests, e.g. ./calc")
	limit := flag.Int("limit", 0, "run at most this many mutants (0: all)")
	jobs := flag.Int("j", runtime.GOMAXPROCS(0), "parallel mutant runs")
	noB := flag.Bool("nob", false, "skip variant B")
	only := flag.String("only", "", "keep only these mutants: 'file:line mutator', comma-separated, ~ for the space; prints the old version's output")
	flag.Parse()
	start := time.Now()
	t := map[string]time.Duration{}

	srcBefore, srcAfter := testFuncs(*before, *pkg), testFuncs(*after, *pkg)
	t0 := time.Now()
	passBefore, passAfter := results(*before, *pkg), results(*after, *pkg)
	t["baseline"] = time.Since(t0)

	var old, nw []string
	for name, src := range srcBefore {
		if !passBefore[name] {
			continue
		}
		s, ok := srcAfter[name]
		switch {
		case !ok:
			old = append(old, name) // deleted, passed before
		case s != src && passAfter[name]:
			old, nw = append(old, name), append(nw, name)
		}
	}
	for name := range srcAfter {
		if _, ok := srcBefore[name]; !ok && passAfter[name] {
			nw = append(nw, name) // added by the edit, e.g. a rename's new name
		}
	}
	slices.Sort(old)
	slices.Sort(nw)
	var red, others []string
	for name := range srcAfter {
		if _, ok := passAfter[name]; !ok {
			continue
		}
		if !passAfter[name] {
			red = append(red, name)
		} else if !slices.Contains(nw, name) {
			others = append(others, name)
		}
	}
	slices.Sort(red)
	slices.Sort(others)
	if *noB {
		others = nil
	}
	fmt.Printf("touched old=%v new=%v; red after=%v; other passing=%d\n", old, nw, red, len(others))
	if len(old) == 0 {
		fmt.Printf("VERDICT allow (nothing touched, no runs) total=%s\n", time.Since(start).Round(time.Millisecond))
		return
	}

	t0 = time.Now()
	mod := module(*before)
	cov := coverage(*before, *pkg, mod, old)
	t["coverage"] = time.Since(t0)
	var dirs []string
	for f := range cov {
		if d := filepath.Dir(f); !slices.Contains(dirs, d) {
			dirs = append(dirs, d)
		}
	}
	slices.Sort(dirs)

	t0 = time.Now()
	var ms []mutant
	all := 0
	for _, d := range dirs {
		l := list(*before, d)
		all += len(l)
		for _, m := range l {
			if cov[filepath.Clean(m.File)][m.Line] {
				ms = append(ms, m)
			}
		}
	}
	t["list"] = time.Since(t0)
	fmt.Printf("scope: %d packages %v, %d mutants listed, %d on lines the old versions ran\n", len(dirs), dirs, all, len(ms))
	if *only != "" {
		keep := strings.Split(strings.ReplaceAll(*only, "~", " "), ",")
		ms = slices.DeleteFunc(ms, func(m mutant) bool {
			return !slices.Contains(keep, fmt.Sprintf("%s:%d %s", m.File, m.Line, m.Mutator))
		})
		fmt.Printf("only: %d mutants\n", len(ms))
	}
	if *limit > 0 && len(ms) > *limit {
		ms = ms[:*limit]
	}

	t0 = time.Now()
	out := make([]outcome, len(ms))
	next := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < *jobs; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, a := copyTree(*before), copyTree(*after)
			defer os.RemoveAll(b)
			defer os.RemoveAll(a)
			for i := range next {
				out[i] = runMutant(ms[i], b, a, *pkg, old, nw, others)
			}
		}()
	}
	for i := range ms {
		next <- i
	}
	close(next)
	wg.Wait()
	t["mutants"] = time.Since(t0)

	var lostA, lostB, runsA, runsB, runsBefore int
	var sumA, sumB, sumBefore time.Duration
	for _, o := range out {
		if len(nw) > 0 {
			runsA++
			sumA += o.DurA
		}
		if o.RanB {
			runsB++
			sumB += o.DurB
		}
		if o.RanBefore {
			runsBefore++
			sumBefore += o.DurBefore
		}
		if o.Before && !o.CaughtA {
			lostA++
			tag := "lost"
			if o.CaughtB {
				tag = "lost to the new versions, caught by another test"
			} else {
				lostB++
			}
			fmt.Printf("  %s: %s:%d %s\n", tag, o.M.File, o.M.Line, o.M.Mutator)
			if *only != "" {
				fmt.Printf("    diff:\n%s    old version on the before tree:\n%s\n", o.M.Diff, o.OutBefore)
			}
		}
	}
	verdict := func(n int) string {
		if n > 0 {
			return "deny"
		}
		return "allow"
	}
	fmt.Printf("runs: A %d (avg %s), B %d (avg %s), before %d (avg %s)\n", runsA, avg(sumA, runsA), runsB, avg(sumB, runsB), runsBefore, avg(sumBefore, runsBefore))
	fmt.Printf("time: baseline %s, coverage %s, list %s, mutants %s (j=%d), total %s\n",
		t["baseline"].Round(time.Millisecond), t["coverage"].Round(time.Millisecond), t["list"].Round(time.Millisecond),
		t["mutants"].Round(time.Millisecond), *jobs, time.Since(start).Round(time.Millisecond))
	fmt.Printf("VERDICT A (new versions only): %s (%d lost); B (+ other passing tests): %s (%d lost)\n", verdict(lostA), lostA, verdict(lostB), lostB)
}

func avg(d time.Duration, n int) time.Duration {
	if n == 0 {
		return 0
	}
	return (d / time.Duration(n)).Round(time.Millisecond)
}

// runMutant runs the old versions only if the new ones miss m: caught
// after is never lost.
func runMutant(m mutant, b, a, pkg string, old, nw, others []string) outcome {
	o := outcome{M: m}
	if len(nw) > 0 {
		o.CaughtA, o.DurA, _ = caught(a, m, pkg, nw)
	}
	if o.CaughtA {
		return o
	}
	if len(others) > 0 {
		o.RanB = true
		o.CaughtB, o.DurB, _ = caught(a, m, pkg, others)
	}
	o.RanBefore = true
	o.Before, o.DurBefore, o.OutBefore = caught(b, m, pkg, old)
	return o
}

// caught applies m in tree, runs tests of pkg (exit code: caught), and
// restores the file.
func caught(tree string, m mutant, pkg string, tests []string) (bool, time.Duration, string) {
	path := filepath.Join(tree, m.File)
	orig, err := os.ReadFile(path)
	check(err)
	mutated, err := applyDiff(string(orig), m.Diff)
	check(err)
	check(os.WriteFile(path, []byte(mutated), 0o644))
	defer func() { check(os.WriteFile(path, orig, 0o644)) }()
	t0 := time.Now()
	cmd := exec.Command("go", "test", "-count=1", "-timeout=60s", "-run", "^("+strings.Join(tests, "|")+")$", pkg)
	cmd.Dir = tree
	b, err := cmd.CombinedOutput()
	if _, ok := err.(*exec.ExitError); err != nil && !ok {
		check(err)
	}
	return err != nil, time.Since(t0), string(b)
}

// testFuncs maps each top-level test of pkg's _test.go files to its source.
func testFuncs(tree, pkg string) map[string]string {
	out := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(tree, pkg, "*_test.go"))
	for _, f := range files {
		src, err := os.ReadFile(f)
		check(err)
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, f, src, 0)
		check(err)
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if ok && fd.Recv == nil && strings.HasPrefix(fd.Name.Name, "Test") {
				out[fd.Name.Name] = string(src[fs.Position(fd.Pos()).Offset:fs.Position(fd.End()).Offset])
			}
		}
	}
	return out
}

// results runs pkg's tests with -json: top-level test -> passed.
func results(tree, pkg string) map[string]bool {
	cmd := exec.Command("go", "test", "-count=1", "-json", pkg)
	cmd.Dir = tree
	stdout, err := cmd.Output()
	if _, ok := err.(*exec.ExitError); err != nil && !ok {
		check(err)
	}
	out := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		var e struct{ Action, Test string }
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Test == "" || strings.Contains(e.Test, "/") {
			continue
		}
		switch e.Action {
		case "pass":
			out[e.Test] = true
		case "fail":
			out[e.Test] = false
		}
	}
	return out
}

func module(tree string) string {
	data, err := os.ReadFile(filepath.Join(tree, "go.mod"))
	check(err)
	for _, l := range strings.Split(string(data), "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[0] == "module" {
			return f[1]
		}
	}
	panic("no module line")
}

// coverage runs the tests in tree with a cover profile over the whole
// module: relative file -> lines run.
func coverage(tree, pkg, mod string, tests []string) map[string]map[int]bool {
	prof := filepath.Join(os.TempDir(), fmt.Sprintf("poc223-%d.out", time.Now().UnixNano()))
	defer os.Remove(prof)
	cmd := exec.Command("go", "test", "-count=1", "-coverpkg="+mod+"/...", "-coverprofile="+prof, "-run", "^("+strings.Join(tests, "|")+")$", pkg)
	cmd.Dir = tree
	if b, err := cmd.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("coverage run: %v\n%s", err, b))
	}
	data, err := os.ReadFile(prof)
	check(err)
	out := map[string]map[int]bool{}
	for _, l := range strings.Split(string(data), "\n")[1:] {
		// path/file.go:12.3,14.2 2 1
		colon := strings.LastIndex(l, ":")
		f := strings.Fields(l)
		if colon < 0 || len(f) != 3 || f[2] == "0" {
			continue
		}
		file := strings.TrimPrefix(strings.TrimPrefix(l[:colon], mod), "/")
		rng := strings.Split(strings.Fields(l[colon+1:])[0], ",")
		from, _ := strconv.Atoi(strings.Split(rng[0], ".")[0])
		to, _ := strconv.Atoi(strings.Split(rng[1], ".")[0])
		if out[file] == nil {
			out[file] = map[int]bool{}
		}
		for i := from; i <= to; i++ {
			out[file][i] = true
		}
	}
	return out
}

// list runs mutago --exec=true on the package dir in a copy of tree: every
// mutant lands under killed, no test runs (research/one-pass-poc.md).
func list(tree, dir string) []mutant {
	c := copyTree(tree)
	defer os.RemoveAll(c)
	cmd := exec.Command("sh", "-c", mutagoRun, "sh", "--exec=true", "--no-diffs", "--output-statuses=x", "--exec-timeout=60", "./"+dir)
	cmd.Dir = c
	if b, err := cmd.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("mutago: %v\n%s", err, b))
	}
	data, err := os.ReadFile(filepath.Join(c, "report.json"))
	check(err)
	var r struct {
		Killed []struct {
			Mutator struct {
				MutatorName       string
				OriginalFilePath  string
				OriginalStartLine int
			}
			Diff, ID string
		}
	}
	check(json.Unmarshal(data, &r))
	var out []mutant
	for _, e := range r.Killed {
		out = append(out, mutant{ID: e.ID, File: e.Mutator.OriginalFilePath, Line: e.Mutator.OriginalStartLine, Mutator: e.Mutator.MutatorName, Diff: e.Diff})
	}
	return out
}

func copyTree(tree string) string {
	d, err := os.MkdirTemp("", "poc223-")
	check(err)
	b, err := exec.Command("cp", "-a", tree+"/.", d).CombinedOutput()
	if err != nil {
		panic(fmt.Sprintf("cp: %v %s", err, b))
	}
	return d
}

// applyDiff is judge.ApplyDiff (internal/judge/judge.go) at 837f221.
func applyDiff(src, diff string) (string, error) {
	lines := strings.SplitAfter(src, "\n")
	var out []string
	next, inHunk := 0, false
	for _, d := range strings.SplitAfter(diff, "\n") {
		switch {
		case strings.HasPrefix(d, "@@ "):
			var from int
			if _, err := fmt.Sscanf(strings.Fields(d)[1], "-%d", &from); err != nil {
				return "", fmt.Errorf("hunk header %q", d)
			}
			start := max(from-1, 0)
			if start < next || start > len(lines) {
				return "", fmt.Errorf("hunk out of place: %q", d)
			}
			out = append(out, lines[next:start]...)
			next, inHunk = start, true
		case !inHunk || d == "":
		case d[0] == '+':
			out = append(out, d[1:])
		case d[0] == ' ' || d[0] == '-':
			if next >= len(lines) || lines[next] != d[1:] {
				return "", fmt.Errorf("line %d does not match the diff", next+1)
			}
			if d[0] == ' ' {
				out = append(out, lines[next])
			}
			next++
		default:
			return "", fmt.Errorf("unsupported diff line %q", d)
		}
	}
	return strings.Join(append(out, lines[next:]...), ""), nil
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
EOF

cat >inner.sh <<'EOF'
#!/bin/sh
# Runs in the go container (/w): the driver on each case given, or all.
cd /w
(cd driver && go build -o /tmp/poc223 .) || exit 1
cases=${*:-$(ls fx)}
for c in $cases; do
	case $c in
	t3*) pkg=. ;;
	t*) pkg=./internal/covcache ;;
	*) pkg=./calc ;;
	esac
	echo "== $c"
	/tmp/poc223 -before "fx/$c/before" -after "fx/$c/after" -pkg "$pkg" ${POC_ARGS:-}
done
EOF

# TODD_EXEC is a command prefix: split on purpose.
# shellcheck disable=SC2086
exec $TODD_EXEC sh inner.sh "$@"
