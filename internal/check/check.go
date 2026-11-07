package check

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/parsing"
)

// Check is todd's harness-free core: may file (relative to the project
// root) get this new content? The project is never changed. A check that
// takes longer than TODD_DEADLINE is denied, so it ends before the hook's
// timeout lets the edit through unjudged (#82).
func Check(l lang.Language, c Config, root, file, content string) (verdict judge.Verdict) {
	defer func(start time.Time) {
		logLine(c, "check", "file", file, "verdict", verdict.Verdict, "cause", verdict.Cause, "ms", time.Since(start).Milliseconds())
	}(time.Now())
	if l == nil {
		return judge.Denied("todd-error", "todd found no project root at or above "+root+": run todd inside a project (a go.mod marks one)")
	}
	limit, err := time.ParseDuration(c.deadline)
	if err != nil {
		return judge.Denied("todd-error", "TODD_DEADLINE: "+err.Error())
	}
	c.until = time.Now().Add(limit)
	c.outcomes = &outcomeCache{l: l, root: root}
	c = withRoot(c, root)
	v := checkEdit(l, c, root, file, content)
	if time.Now().After(c.until) {
		return judge.Denied("todd-error", "the check took longer than TODD_DEADLINE ("+c.deadline+"): raise it, and the hook's timeout above it")
	}
	return v
}

// withRoot is c that gives the exec prefix the project root as TODD_ROOT,
// e.g. to mount vendor/ into the shadow copy (#287). A root c has stays:
// CheckTreeOf's project, not its worktree (#280).
func withRoot(c Config, root string) Config {
	if slices.ContainsFunc(c.env, func(kv string) bool { return strings.HasPrefix(kv, "TODD_ROOT=") }) {
		return c
	}
	abs, _ := filepath.Abs(root) // ponytail: no working dir, no root; the prefix sees TODD_ROOT=
	c.env = append(slices.Clip(c.env), "TODD_ROOT="+abs)
	return c
}

// CheckTreeOf is CheckTree of tree, a git tree-ish such as the staged tree
// (git write-tree), against base (#280): in a git worktree of base that holds
// tree's files. The project at root is never changed.
func CheckTreeOf(l lang.Language, c Config, root, base, tree string) judge.Verdict {
	dir, done, problem := worktree(root, base)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	defer done()
	// tree as the project names it: in the worktree, HEAD is the base. One it
	// does not know reads as "", which read-tree refuses.
	id, _ := exec.Command("git", "-C", root, "rev-parse", "--verify", tree+"^{tree}").Output()
	if out, err := exec.Command("git", "-C", dir, "read-tree", "-u", "--reset", strings.TrimSpace(string(id))).CombinedOutput(); err != nil {
		return judge.Denied("todd-error", "git could not check out "+tree+" ("+strings.TrimSpace(string(out))+")")
	}
	copyIgnored(l, root, dir)
	// The map of HEAD is the project's, not the worktree's: built once.
	if head, ok := covcache.LoadHead(root); ok {
		_ = covcache.SaveHead(dir, head)
	}
	v := CheckTree(l, withRoot(c, root), dir, "HEAD")
	if head, ok := covcache.LoadHead(dir); ok {
		_ = covcache.SaveHead(root, head)
	}
	return v
}

// CheckTree judges a checkpoint: the working tree of the project at root
// against the base tree-ish (#276). An adapter that parses through the exec
// prefix (lang.Parser) parses from root, once for all its files (#305).
func CheckTree(l lang.Language, c Config, root, base string) (verdict judge.Verdict) {
	defer func(start time.Time) {
		logLine(c, "checkpoint", "base", base, "verdict", verdict.Verdict, "cause", verdict.Cause, "ms", time.Since(start).Milliseconds())
	}(time.Now())
	if l == nil {
		return judge.Denied("todd-error", "todd found no project root at or above "+root+": run todd inside a project (a go.mod marks one)")
	}
	c = withRoot(c, root)
	l = parsing.Wrap(l, root, func(stdin []byte, argv []string) ([]byte, error) {
		c := c
		c.stdin = stdin
		stdout, _, _, err := run(c, root, c.testTimeout, argv)
		return stdout, err
	})
	verify := exec.Command("git", "rev-parse", "--verify", base)
	verify.Dir = root
	if verify.Run() != nil {
		return judge.Denied("todd-error", "git does not know the base "+base+": pass a branch, tag or commit")
	}
	// A changed lock file: the mounted vendor folder may not match it (#287).
	// ponytail: an untracked lock file is not in git's diff.
	if v, ok := l.(lang.Vendored); ok {
		dir, lock := v.Vendor()
		var differs *exec.ExitError
		if err := exec.Command("git", "-C", root, "diff", "--quiet", base, "--", lock).Run(); errors.As(err, &differs) && differs.ExitCode() == 1 {
			return judge.Verdict{Verdict: "allow", Cause: "skipped", Reason: lock + " differs from " + base + ": the mounted " + dir + "/ may not match it, so todd skips this checkpoint"}
		}
	}
	headMap(l, c, root)
	r, _, problem := shadowResult(l, c, root, nil)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if r != lang.Green {
		return judge.Denied(r.String(), "a checkpoint needs a green tree: make the tests pass, then check again")
	}
	files := cycle.ChangedFiles(l, root, lang.Production)
	if len(files) == 0 {
		return testsSinceBase(l, c, root)
	}
	// The base is HEAD until #280. From red, the whole change since the
	// base meets the over-implemented rule. With no test changed, or changed
	// tests that pass on the base's production code, it is a refactor and
	// meets the untested-change rule (Q75).
	before := judge.State{Result: lang.Red}
	if len(cycle.ChangedFiles(l, root, lang.Test)) == 0 || baseGreen(l, c, root) {
		before.Result = lang.Green
	}
	file := slices.Min(slices.Collect(maps.Keys(files)))
	return checkRed(l, c, root, file, files[file], before)
}

// testsSinceBase judges a change to tests only as a test refactor (Q75): each
// changed test file, as an edit to a git worktree of the base. ponytail: a
// deleted test file and dirty files of other kinds are not in that worktree.
func testsSinceBase(l lang.Language, c Config, root string) judge.Verdict {
	tests := cycle.ChangedFiles(l, root, lang.Test)
	if len(tests) == 0 {
		return judge.Allow("green")
	}
	base, done, problem := worktree(root, "HEAD")
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	defer done()
	verdict := judge.Allow("green")
	for _, f := range slices.Sorted(maps.Keys(tests)) {
		if verdict = checkTest(l, c, base, f, tests[f]); verdict.Verdict != "allow" {
			return verdict
		}
		// ponytail: the worktree is ours; a failed write leaves the base's
		// version of f for the next file's check.
		_ = os.WriteFile(filepath.Join(base, f), []byte(tests[f]), 0o644)
	}
	return verdict
}

// worktree checks treeish out into a new git worktree of the repo at root:
// the dir of root in it, and done, which removes it and its caches.
func worktree(root, treeish string) (dir string, done func(), problem string) {
	wt, _ := os.MkdirTemp("", "todd-base-") // none: git cannot add the worktree at ""
	add := exec.Command("git", "worktree", "add", "--detach", wt, treeish)
	add.Dir = root
	if out, err := add.CombinedOutput(); err != nil {
		_ = os.RemoveAll(wt)
		return "", nil, "git could not check out the base (" + strings.TrimSpace(string(out)) + ")"
	}
	rel, _ := exec.Command("git", "-C", root, "rev-parse", "--show-prefix").Output() // the worktree add ran: git knows root
	dir = filepath.Join(wt, strings.TrimSpace(string(rel)))
	return dir, func() {
		covcache.Drop(dir) // the cache is keyed by the root, new each time
		_ = exec.Command("git", "-C", root, "worktree", "remove", "--force", wt).Run()
		_ = os.RemoveAll(wt)
	}, ""
}

// headMap gives root a map of HEAD when it has none (#286): a checkpoint's
// dirty tree never builds one, and without it every test runs. It is built
// in a git worktree of HEAD, as on a clean tree. A problem leaves it out:
// every test runs. ponytail: a map of an older HEAD stays, its stale units
// run; #280 and #136 build one of another tree-ish.
func headMap(l lang.Language, c Config, root string) {
	if _, ok := covcache.LoadHead(root); ok {
		return
	}
	base, done, problem := worktree(root, "HEAD")
	if problem != "" {
		return
	}
	defer done()
	// The files git ignores (.env, caches) are in the tree a checkpoint
	// judges too: without them each would be a change. ponytail: a copy
	// that fails leaves that change in, its tests run.
	copyIgnored(l, root, base)
	_, _ = beforeResult(l, c, base)
	if head, ok := covcache.LoadHead(base); ok {
		_ = covcache.SaveHead(root, head)
	}
}

// copyIgnored copies the files git ignores in root to dst, all but l's
// vendor folder.
func copyIgnored(l lang.Language, root, dst string) {
	ignored, _ := exec.Command("git", "-C", root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory").Output()
	for _, p := range strings.FieldsFunc(string(ignored), func(r rune) bool { return r == 0 }) {
		if p = strings.TrimSuffix(p, "/"); !slices.Contains(vendorOf(l), p) {
			_ = copyTree(filepath.Join(root, p), filepath.Join(dst, p))
		}
	}
}

// baseGreen says the tests as they are pass on the base's production code,
// as a production edit on a green tree (Q75). A problem is not green: the
// checks after it report it. ponytail: a new production file is emptied, not
// removed; an empty file that builds reads as absent, one that does not is
// red, as a test of missing code is.
func baseGreen(l lang.Language, c Config, root string) bool {
	base := map[string]string{}
	for f := range cycle.ChangedFiles(l, root, lang.Production) {
		show := exec.Command("git", "show", "HEAD:"+filepath.ToSlash(f))
		show.Dir = root
		head, _ := show.Output() // a new file: none
		base[f] = string(head)
	}
	s, _ := shadowUnits(l, c, root, base, false)
	return s.Result == lang.Green
}

func checkEdit(l lang.Language, c Config, root, file, content string) judge.Verdict {
	if !filepath.IsLocal(file) {
		return judge.Denied("todd-error", "the file "+file+" is not inside the project "+root)
	}
	switch l.Classify(file) {
	case lang.Other:
		return judge.Allow("other")
	case lang.Test:
		return checkTest(l, c, root, file, content)
	}
	before, problem := beforeResult(l, c, root)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if o := judge.Transition(lang.Production, before, judge.State{}); o.Next == judge.Final {
		return o.Verdict
	}
	return checkRed(l, c, root, file, content, before)
}

// PrintResult prints the test result of the project at dir as JSON. The
// tests run in a shadow copy, so the analysis never touches the project.
// A problem goes to stderr as the hook's reason, exit 1.
func PrintResult(l lang.Language, c Config, dir string) {
	problem := ""
	if l == nil {
		fmt.Fprintln(os.Stderr, "todd-error: todd found no project root at or above "+dir+": run todd inside a project (a go.mod marks one)")
		os.Exit(1)
	}
	c = withRoot(c, dir)
	shadow, err := shadowCopy(dir, vendorOf(l)...)
	if err != nil {
		problem = "todd could not copy the project (" + err.Error() + ")"
	} else {
		var r lang.Result
		var cause string
		r, cause, problem = testResult(l, c, shadow, nil)
		_ = os.RemoveAll(shadow)
		if problem == "" {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]string{"result": r.String(), "cause": cause})
			return
		}
	}
	fmt.Fprintln(os.Stderr, "todd-error: "+problem)
	os.Exit(1)
}

// checkRed judges a production edit on a red or amber tree
// (#7, #222): allowed, unless it breaks a test that passed (Q67) or it
// turns the tests green while a line it changed has a mutant no test
// detects (or no test runs): then it does more than the tests demand.
func checkRed(l lang.Language, c Config, root, file, content string, before judge.State) judge.Verdict {
	green := before.Result == lang.Green
	after, problem := shadowUnits(l, c, root, map[string]string{file: content}, !green)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	o := judge.Transition(lang.Production, before, after)
	if o.Next == judge.RunBeforeFailed {
		_, results, problem := unitsResult(l, c, root, nil, judge.RerunBefore(before, after))
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
		before = judge.Reran(before, after, results)
		o = judge.Transition(lang.Production, before, after)
	}
	if o.Next == judge.Final {
		return o.Verdict
	}
	// Every production file changed since HEAD, not only this one: the
	// others may have changed while the tests stayed red (#134).
	files := cycle.ChangedProduction(l, root, file, content)
	// Only the packages with changed lines are mutated (Q33, Q61), on those
	// lines only in diff mode (Q76).
	scope, problem := cycle.ScopeOf(l, root, file, content)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	// A changed statement no test runs needs no mutant to tell (#260); an
	// embedded file may run as a copy coverage cannot see.
	cov, problem := testUnits(l, c, root, files)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	var unrun []string
	for _, f := range slices.Sorted(maps.Keys(scope.Lines)) {
		if !slices.Contains(cov.Embedded, f) {
			stmts, _ := l.StatementLines([]byte(files[f])) // unreadable: it does not build either
			for _, line := range covcache.Unrun(cov.Units, f, scope.Lines[f], stmts) {
				unrun = append(unrun, fmt.Sprintf("%s:%d", f, line))
			}
		}
	}
	if len(unrun) > 0 {
		return judge.Unrun(green, unrun)
	}
	// Where the adapter has a diff mode, it mutates only the changed lines,
	// not the functions holding them (#361, ADR 0010).
	dl, mutated := cycle.Diffing(l, root, files)
	left, problem := survivors(dl, c, root, files, mutated, scope.Packages, scope.Changed)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if green {
		return judge.Refactor(left)
	}
	return judge.OverImplemented(left)
}

// survivors are the mutants of targets (package dir -> functions) on
// lines keep accepts that no test detects, with files (path -> content) in
// place: first each package's own tests, in a mutation run with mutated set
// (files and what the run needs), then the tests that ran their lines.
func survivors(l lang.Language, c Config, root string, files, mutated map[string]string, targets map[string]cycle.Target, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	var left []lang.Mutant
	for pkg, t := range targets {
		names := t.Funcs
		if t.Whole {
			names = nil
		}
		set, problem := mutantSet(l, c, l.ParseSurvivors, root, pkg, mutated, names)
		if problem != "" {
			return nil, problem
		}
		for m := range set {
			if keep(m) {
				left = append(left, m)
			}
		}
	}
	left, problem := survivingAllTests(l, c, root, files, left)
	if problem != "" {
		return nil, "the second mutation pass failed, which should not happen as the runs before it worked: " + problem
	}
	return left, ""
}

// dirtyTests names the tests in every test file that differs from git HEAD
// or is new (Q59), with files (relative path -> content) set.
func dirtyTests(l lang.Language, root string, files map[string]string) []string {
	changed := cycle.ChangedFiles(l, root, lang.Test)
	maps.Copy(changed, files)
	var names []string
	for _, content := range changed {
		tests, _ := l.Tests([]byte(content)) // unreadable: it does not build either
		names = slices.AppendSeq(names, maps.Keys(tests))
	}
	return names
}

// atStatement is mutant m, from source src, at the start of its statement,
// where coverage counts it: a switch runs its case lines (#331).
func atStatement(l lang.Language, src []byte, m lang.Mutant) lang.Mutant {
	stmts, _ := l.StatementLines(src) // unreadable: it does not build either
	if s, ok := stmts[m.Line]; ok {
		m.Line = s
	}
	return m
}

// survivingAllTests keeps the mutants that the project's tests do not
// detect either, with files (path -> content) in place and each mutant
// applied to its file. Mutation runs only the tests of the mutated package;
// tests elsewhere, e.g. of a binary they build, may detect a mutant (#118).
// Each mutant meets only the tests that ran its statement; a statement no
// test ran survives without a run. A mutant in an embedded file meets all
// tests: a copy of it may run where coverage cannot see. At most GOMAXPROCS
// runs at a time (default: one per CPU).
func survivingAllTests(l lang.Language, c Config, root string, files map[string]string, mutants []lang.Mutant) ([]lang.Mutant, string) {
	cov, problem := testUnits(l, c, root, files)
	if problem != "" {
		return nil, problem
	}
	killers := covcache.LoadKillers(root)        // the unit that last detected each mutant (#230, Q68)
	plans := make([]covcache.Plan, len(mutants)) // before the runs: parses are not safe for parallel use
	fulls := make([]covcache.Plan, len(mutants)) // without the hint: what a check runs before it knows a killer (#349)
	for i, m := range mutants {
		at := atStatement(l, []byte(files[filepath.Clean(m.File)]), m)
		plans[i], fulls[i] = covcache.PlanFor(cov, at, killers[m.ID]), covcache.PlanFor(cov, at, [2]string{})
	}
	survives := make([]bool, len(mutants))
	problems := make([]string, len(mutants))
	detected := make([][2]string, len(mutants)) // by its first failing unit; zero if none can be told
	took := make([]time.Duration, len(mutants))
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, m := range mutants {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := plans[i]
			if p.Skip {
				survives[i] = true
				return
			}
			slots <- struct{}{}
			defer func() { <-slots }()
			start := time.Now()
			defer func() { took[i] = time.Since(start) }()
			src, ok := files[filepath.Clean(m.File)]
			if !ok { // a file the edit did not change (#429)
				b, _ := os.ReadFile(filepath.Join(root, m.File)) // unreadable: the diff does not apply
				src = string(b)
			}
			mutated, err := judge.ApplyDiff(src, m.Diff)
			if err != nil {
				problems[i] = fmt.Sprintf("todd could not apply the mutant %s:%d %s (%s)", m.File, m.Line, m.Mutator, err)
				return
			}
			set := maps.Clone(files)
			set[filepath.Clean(m.File)] = mutated
			if p.Alone != nil {
				if o, ok := storedUnits(l, c, set, fulls[i].Rest); ok { // all its units at once, stored before the hint
					survives[i], detected[i] = o.Result == lang.Green, covcache.FirstFailed(fulls[i].Among, o.Units)
					return
				}
				result, results, problem := unitsOutcome(l, unitsLimit(c, p.Alone), root, set, p.Alone)
				if problem != "" || result != lang.Green {
					problems[i], detected[i] = problem, covcache.FirstFailed(p.Alone, results)
					return
				}
			}
			result, results, problem := unitsOutcome(l, unitsLimit(c, p.Rest), root, set, p.Rest)
			problems[i], survives[i], detected[i] = problem, result == lang.Green, covcache.FirstFailed(p.Among, results)
		}()
	}
	wg.Wait()
	var left []lang.Mutant
	for i, m := range mutants {
		if problems[i] != "" {
			return nil, problems[i]
		}
		if !plans[i].Skip {
			logLine(c, "pass 2 mutant", "file", m.File, "line", m.Line, "mutator", m.Mutator, "units", len(fulls[i].Among), "survived", survives[i], "ms", took[i].Milliseconds())
		}
		if survives[i] {
			left = append(left, m)
		}
		if detected[i] == ([2]string{}) {
			delete(killers, m.ID)
		} else {
			killers[m.ID] = detected[i]
		}
	}
	_ = covcache.SaveKillers(root, killers) // a lost store costs runs, never a verdict
	return left, ""
}

// testUnits is coverageMap without telling a timeout apart.
func testUnits(l lang.Language, c Config, root string, files map[string]string) (lang.CoverageMap, string) {
	m, _, problem := coverageMap(l, c, root, files)
	return m, problem
}

// coverageMap runs each test unit alone with coverage in a shadow copy of
// root (with files set) and returns the code each one ran. Any failure is
// one problem: the map is all or nothing; timedOut says the run was killed
// at the test timeout. The map is cached (#145): only the units the
// changes since the cached map may affect run again.
func coverageMap(l lang.Language, c Config, root string, files map[string]string) (m lang.CoverageMap, timedOut bool, problem string) {
	shadow, problem := shadowWith(root, files, vendorOf(l)...)
	if problem != "" {
		return lang.CoverageMap{}, false, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	now, err := covcache.Scan(shadow, l)
	if err != nil {
		return lang.CoverageMap{}, false, "todd could not read the shadow copy (" + err.Error() + ")"
	}
	cached, ok := covcache.Load(root)
	var only []lang.Unit
	if ok {
		stale, all := covcache.Stale(cached, now)
		if !all && len(stale) == 0 {
			m := covcache.Moved(cached.Map, cached.Tree, now)
			_ = covcache.Save(root, covcache.Cache{Tree: now, Map: m}) // the map of now: of HEAD if clean (#194)
			return m, false, ""
		}
		if !all {
			only = stale
		}
	}
	a := l.Units(c.testTimeout, only)
	werr := writeFiles(shadow, a.Files)
	stdout, _, timedOut, err := run(c, shadow, c.testTimeout, a.Argv)
	cov, perr := l.ParseUnits(stdout)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		return lang.CoverageMap{}, timedOut, "todd could not build the coverage map (" + fmt.Sprint(err) + ")"
	}
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		cov = covcache.Merge(covcache.Moved(covcache.Forget(cached.Map, only), cached.Tree, now), cov, whole...) // a data set gone leaves the map (#227)
	}
	_ = covcache.Save(root, covcache.Cache{Tree: now, Map: cov}) // no cache: the next map is built in full
	return cov, false, ""
}

// vendorOf is the folder of l's dependencies that the exec prefix mounts, for
// shadowCopy; none if l is not lang.Vendored (#287).
func vendorOf(l lang.Language) []string {
	if v, ok := l.(lang.Vendored); ok {
		dir, _ := v.Vendor()
		return []string{dir}
	}
	return nil
}

// shadowWith copies root to a new shadow copy, with each of files (relative
// path -> content) set, and vendor (vendorOf) left out. The caller removes it.
func shadowWith(root string, files map[string]string, vendor ...string) (shadow, problem string) {
	shadow, err := shadowCopy(root, vendor...)
	if err != nil {
		return "", "todd could not copy the project to run the tests (" + err.Error() + ")"
	}
	for file, content := range files {
		path := filepath.Join(shadow, file)
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err == nil {
			err = os.WriteFile(path, []byte(content), 0o644)
		}
		if err != nil {
			_ = os.RemoveAll(shadow)
			return "", "todd could not write the shadow copy (" + err.Error() + ")"
		}
	}
	return shadow, ""
}

// shadowResult runs the tests in a shadow copy of root, with files (relative
// path -> content) set. The project is never changed. Only green needs every
// test (Q59): red from the dirty tests is the answer.
func shadowResult(l lang.Language, c Config, root string, files map[string]string) (r lang.Result, cause, problem string) {
	s, problem := shadowUnits(l, c, root, files, false)
	return s.Result, s.Cause, problem
}

// shadowUnits is shadowResult with whether each unit that ran passed. With
// affected, red dirty tests do not end the runs: the affected tests run
// too, so a production edit on red sees each test it breaks (Q67).
func shadowUnits(l lang.Language, c Config, root string, files map[string]string, affected bool) (s judge.State, problem string) {
	shadow, problem := shadowWith(root, files, vendorOf(l)...)
	if problem != "" {
		return s, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, _, _, _ := run(c, shadow, c.testTimeout, l.NamedTestsCommand(c.testTimeout, dirtyTests(l, root, files)))
	s.Units = l.UnitResults(stdout)
	s.Result, s.Cause = l.Parse(stdout)
	if s.Result == lang.Red && !affected || s.Result == lang.Green && testOnly(l, root, files) {
		return s, ""
	}
	runs := []judge.Run{{Result: s.Result, Cause: s.Cause, Final: s.Result == lang.Red}}
	// A failed build is final (#197): no further test turns it red or green.
	// With affected the affected tests still run, so a test the edit breaks
	// in another package is seen (#222).
	if s.Cause == "compile-error" {
		runs[0].Final = true
		if !affected {
			return s, ""
		}
	}
	units := affectedUnits(l, c, root, shadow)
	if units != nil && len(units) == 0 {
		runs = append(runs, judge.Run{Result: lang.Green}) // no affected test (#194)
	} else {
		var r lang.Result
		var cause string
		r, cause, stdout, problem = testRun(l, c, shadow, units)
		if units != nil && r == lang.Amber && cause == "zero-tests" {
			// None of them is left, e.g. a package's last test deleted (#277):
			// all tests say whether the project has any.
			r, cause, stdout, problem = testRun(l, c, shadow, nil)
		}
		maps.Copy(s.Units, l.UnitResults(stdout))
		runs = append(runs, judge.Run{Result: r, Cause: cause})
	}
	s.Result, s.Cause = judge.Settle(runs)
	return s, problem
}

// affectedUnits are covcache.Affected for the code in shadow against root's
// HEAD map (ADR 0007, Q66); empty for none, nil for all: no map of HEAD,
// shadow unreadable, or no usable map or package list.
func affectedUnits(l lang.Language, c Config, root, shadow string) []lang.Unit {
	cached, ok := covcache.LoadHead(root)
	if !ok {
		return nil
	}
	now, err := covcache.Scan(shadow, l)
	if err != nil {
		return nil
	}
	return covcache.Affected(cached, now, func() map[string][]string { return packageDeps(l, c, shadow) })
}

// packageDeps is the adapter's dependency tree of the project in dir; nil if
// it cannot be listed.
func packageDeps(l lang.Language, c Config, dir string) map[string][]string {
	stdout, _, _, err := run(c, dir, c.testTimeout, l.DepsCommand())
	deps, perr := l.ParseDeps(stdout)
	if err != nil || perr != nil {
		return nil
	}
	return deps
}

// beforeResult is the test result of root before an edit. A clean tree has
// the last commit's code (docs may differ, #294), and committed counts as
// green (Q57): once its coverage map is built with no failed unit, it is
// green without a run (#193).
func beforeResult(l lang.Language, c Config, root string) (judge.State, string) {
	if cycle.CodeClean(l, root) {
		m, timedOut, problem := coverageMap(l, c, root, nil)
		if timedOut {
			return judge.State{Result: lang.Amber, Cause: "timeout"}, "" // running the tests again would only time out again
		}
		if cached, ok := covcache.Load(root); ok && problem == "" {
			if shadow, err := shadowCopy(root, vendorOf(l)...); err == nil {
				cached.Deps = packageDeps(l, c, shadow) // HEAD's, for import changes (Q66)
				_ = os.RemoveAll(shadow)
			}
			_ = covcache.SaveHead(root, cached) // the clean tree's map is HEAD's (#194)
		}
		if covcache.Green(m) { // a problem comes with an empty map: not green
			return judge.State{Result: lang.Green}, ""
		}
	}
	return shadowUnits(l, c, root, nil, false)
}

// testOnly: no production file differs from git HEAD, with files set. Then
// the dirty tests are the affected tests (ADR 0007, #187).
func testOnly(l lang.Language, root string, files map[string]string) bool {
	for f := range files {
		if l.Classify(f) == lang.Production {
			return false
		}
	}
	return len(cycle.ChangedFiles(l, root, lang.Production)) == 0
}

// packageTests names the tests in the test files of the package in dir
// (relative to root), as they are on disk.
func packageTests(l lang.Language, root, dir string) ([]string, string) {
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if err != nil {
		return nil, "todd could not list the package " + dir + " (" + err.Error() + ")"
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || l.Classify(e.Name()) != lang.Test {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, dir, e.Name()))
		if err != nil {
			return nil, "todd could not read " + e.Name() + " (" + err.Error() + ")"
		}
		tests, err := l.Tests(src)
		if err != nil {
			return nil, "todd could not read the tests in " + e.Name() + " (" + err.Error() + ")"
		}
		names = slices.AppendSeq(names, maps.Keys(tests))
	}
	return names, ""
}

// namedResult runs only the tests of these names in a shadow copy of root.
func namedResult(l lang.Language, c Config, root string, names []string) (r lang.Result, cause, problem string) {
	shadow, problem := shadowWith(root, nil, vendorOf(l)...)
	if problem != "" {
		return 0, "", problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, _, timedOut, err := run(c, shadow, c.testTimeout, l.NamedTestsCommand(c.testTimeout, names))
	if timedOut {
		return lang.Amber, "timeout", ""
	}
	if err != nil {
		return 0, "", "todd could not run the tests (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
	}
	r, cause = l.Parse(stdout)
	return r, cause, ""
}

// unitsResult is shadowResult for only these test units, or all if nil,
// and whether each unit passed (#230).
func unitsResult(l lang.Language, c Config, root string, files map[string]string, units []lang.Unit) (r lang.Result, results map[[2]string]bool, problem string) {
	r, _, results, problem = unitsRun(l, c, root, files, units)
	return r, results, problem
}

// unitsRun is unitsResult with why a result is amber.
func unitsRun(l lang.Language, c Config, root string, files map[string]string, units []lang.Unit) (r lang.Result, cause string, results map[[2]string]bool, problem string) {
	if !c.until.IsZero() && !time.Now().Before(c.until) { // killed at once, a run would only count as timed out (#330)
		return r, cause, results, "the check is past TODD_DEADLINE (" + c.deadline + ")"
	}
	shadow, problem := shadowWith(root, files, vendorOf(l)...)
	if problem != "" {
		return r, cause, results, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	r, cause, stdout, problem := testRun(l, c, shadow, units)
	return r, cause, l.UnitResults(stdout), problem
}

// checkTest applies a test change in a shadow copy and allows it if the
// tests there end red or amber from broken code (ADR 0009), or pass as a
// refactor step.
func checkTest(l lang.Language, c Config, root, file, content string) judge.Verdict {
	if cycle.CodeClean(l, root) {
		_, _ = beforeResult(l, c, root) // saves the map of HEAD for the edits after it (#259)
	}
	after, problem := shadowUnits(l, c, root, map[string]string{file: content}, false)
	var touched []string
	var lost []lang.Mutant
	if problem == "" && after.Result == lang.Red {
		touched, lost, problem = weakened(l, c, root, file, content, after)
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if len(lost) > 0 {
		return judge.Weakened(touched, lost)
	}
	if o := judge.Transition(lang.Test, judge.State{}, after); o.Next == judge.Final {
		return o.Verdict
	}
	v := checkRefactor(l, c, root, file, content)
	if v.Cause != "refactor" || !addsTests(l, c, root, file, content) {
		return v
	}
	kills, problem := addedKills(l, c, root, file, content)
	return cmp.Or(judge.Problem(problem), judge.AddedTests(kills))
}

// addedKills are the mutants that no test detected before a test edit that
// only adds tests and a test detects after it (Q58, #97), in the code the
// added tests ran (for a new file: all the package's tests).
func addedKills(l lang.Language, c Config, root, file, content string) ([]lang.Mutant, string) {
	cov, problem := testUnits(l, c, root, map[string]string{file: content})
	targets, sources := ranTargets(l, root, cov, file, content)
	after := maps.Clone(sources)
	after[file] = content
	var was, left []lang.Mutant
	if problem == "" {
		was, problem = survivors(l, c, root, sources, sources, targets, func(lang.Mutant) bool { return true })
	}
	if problem == "" {
		left, problem = survivingAllTests(l, c, root, after, was)
	}
	return slices.DeleteFunc(was, func(m lang.Mutant) bool { return slices.Contains(left, m) }), problem
}

// weakened: for a test edit after which the tests are red (after), the tests
// it changed that still pass (touched) and the mutants they caught before
// that no passing test catches after it (Q71). Only the code the changed
// tests ran before is mutated (#298); after it, a mutant meets the passing
// tests that ran its line.
func weakened(l lang.Language, c Config, root, file, content string, after judge.State) (touched []string, lost []lang.Mutant, problem string) {
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: no old tests
	was, _ := l.Tests(old)
	now, _ := l.Tests([]byte(content)) // parses: its tests ran
	var changed []string
	for name, src := range was {
		if now[name] != src {
			changed = append(changed, name)
		}
	}
	// A changed helper (a function, not a test) changes every test that ran
	// it (#224): its lines in the file before the edit.
	helpers := map[int]bool{}
	oldShape, _ := l.Shape(old) // a new file: no helpers
	newShape, _ := l.Shape([]byte(content))
	for name, f := range oldShape.Funcs {
		if _, test := was[name]; !test && newShape.Funcs[name].Body != f.Body {
			for line := f.From; line <= f.To; line++ {
				helpers[line] = true
			}
		}
	}
	// A changed test passes after (in some package) or is deleted, or a
	// helper changed: no run before that.
	maybe := len(helpers) > 0
	for u, ok := range after.Units {
		maybe = maybe || ok && slices.Contains(changed, u[1])
	}
	for _, name := range changed {
		_, kept := now[name]
		maybe = maybe || !kept
	}
	if !maybe {
		return nil, nil, ""
	}
	before, problem := testUnits(l, c, root, nil)
	var pkg string
	for p, dir := range before.Packages {
		if dir == filepath.ToSlash(filepath.Dir(file)) {
			pkg = p
		}
	}
	for _, u := range before.Units {
		top, _, _ := strings.Cut(u.Test, "/")
		for _, b := range u.Ran {
			if u.Package == pkg && filepath.Clean(b.File) == filepath.Clean(file) && helpers[b.From] && !slices.Contains(changed, top) {
				changed = append(changed, top)
			}
		}
	}
	var units []lang.Unit
	for _, name := range changed {
		_, kept := now[name]
		passed := slices.ContainsFunc(before.Units, func(u lang.Unit) bool { return u.Package == pkg && u.Test == name && !u.Failed })
		if after.Units[[2]string{pkg, name}] || !kept && passed {
			touched = append(touched, name)
			units = append(units, lang.Unit{Package: pkg, Test: name})
		}
	}
	if len(touched) == 0 {
		return nil, nil, problem
	}
	targets, _ := ranTargets(l, root, before, file, content)
	var mutants []lang.Mutant
	for dir, t := range targets {
		var ms []lang.Mutant
		if problem == "" {
			ms, problem = listMutants(l, c, root, nil, dir, t.Funcs)
		}
		mutants = append(mutants, ms...)
	}
	var hit []bool
	if problem == "" {
		hit, problem = caught(l, c, root, nil, mutants, func(lang.Mutant) []lang.Unit { return units })
	}
	var candidates []lang.Mutant
	for i, m := range mutants {
		if problem == "" && hit[i] {
			candidates = append(candidates, m)
		}
	}
	files := map[string]string{file: content}
	var cov lang.CoverageMap
	if problem == "" {
		cov, problem = testUnits(l, c, root, files)
	}
	passing := slices.DeleteFunc(slices.Clone(cov.Units), func(u lang.Unit) bool { return u.Failed }) // a red test catches no mutant
	var run []lang.Mutant
	covering := map[lang.Mutant][]lang.Unit{} // before the runs: parses are not safe for parallel use
	for _, m := range candidates {
		src, _ := os.ReadFile(filepath.Join(root, m.File)) // a production file: unreadable, it does not build either
		covering[m] = covcache.Covering(passing, atStatement(l, src, m))
		if len(covering[m]) == 0 {
			lost = append(lost, m) // no passing test ran its line: lost without a run
		} else {
			run = append(run, m)
		}
	}
	// The touched tests that still pass caught every candidate before: they
	// meet it first, its other covering tests only if they miss it (#334).
	var alive []lang.Unit
	for _, u := range units {
		if after.Units[[2]string{u.Package, u.Test}] {
			alive = append(alive, u)
		}
	}
	first := make([]bool, len(run))
	if problem == "" && len(alive) > 0 { // no tests: nothing runs, which would count as caught
		first, problem = caught(l, c, root, files, run, func(lang.Mutant) []lang.Unit { return alive })
	}
	var missed []lang.Mutant
	for i, m := range run {
		if problem == "" && !first[i] {
			missed = append(missed, m)
		}
	}
	var is []bool
	if problem == "" {
		is, problem = caught(l, c, root, files, missed, func(m lang.Mutant) []lang.Unit { return covering[m] })
	}
	for i, m := range missed {
		if problem == "" && !is[i] {
			lost = append(lost, m)
		}
	}
	return touched, lost, problem
}

// checkRefactor judges a test edit after which the tests pass (#12): a
// refactor step if they passed before too and still detect every mutant
// they detected before (production files of the test file's package; in a
// package without any, the code its tests ran, #180).
func checkRefactor(l lang.Language, c Config, root, file, content string) judge.Verdict {
	pkg := filepath.Dir(file)
	var before lang.Result
	var cause, problem string
	if testOnly(l, root, nil) {
		// The package's tests, old version: they include the dirty tests and
		// are what the mutants run, so they also time the per-mutant timeout.
		var names []string
		names, problem = packageTests(l, root, pkg)
		names = append(names, dirtyTests(l, root, nil)...)
		switch {
		case problem != "":
		case len(names) == 0: // no affected test: green without a run
			before = lang.Green
		default:
			before, cause, problem = namedResult(l, c, root, names)
		}
	} else {
		before, cause, problem = shadowResult(l, c, root, nil)
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if o := judge.Transition(lang.Test, judge.State{Result: before, Cause: cause}, judge.State{Result: lang.Green}); o.Next == judge.Final {
		return o.Verdict
	}
	kept, problem := oldTestsKept(l, c, root, file, content)
	switch {
	case problem != "":
		return judge.Denied("todd-error", problem)
	case kept:
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	entries, err := os.ReadDir(filepath.Join(root, pkg))
	if err != nil {
		return judge.Denied("todd-error", "todd could not list the package of "+file+" ("+err.Error()+")")
	}
	production, tested := false, false
	for _, e := range entries {
		kind := l.Classify(filepath.Join(pkg, e.Name())) // by path: PHP's tests are what is under tests/
		production = production || (!e.IsDir() && kind == lang.Production)
		tested = tested || kind == lang.Test
	}
	if !production {
		return testOnlyRefactor(l, c, root, file, content)
	}
	if !tested {
		// No tests before the edit: they detected no mutant, none is lost.
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	funcs, problem := covered(l, c, root, pkg, file, content)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	// The tests after the edit first (#185): a mutant they detect is not
	// lost, so the tests before it run only on the functions holding the
	// rest, if any.
	missed, problem := mutantSet(l, c, l.ParseSurvivors, root, pkg, map[string]string{file: content}, funcs)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if len(missed) == 0 {
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	lines := map[string]map[int]bool{} // file -> lines of missed mutants
	for m := range missed {
		f := filepath.Clean(m.File)
		if lines[f] == nil {
			lines[f] = map[int]bool{}
		}
		lines[f][m.Line] = true
	}
	var holding []string
	for f, ls := range lines {
		src, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			return judge.Denied("todd-error", "todd could not read "+f+" ("+err.Error()+")")
		}
		names, err := l.ChangedFuncs(src, ls)
		if err != nil {
			return judge.Denied("todd-error", "todd could not read "+f+" ("+err.Error()+")")
		}
		if names == nil { // a mutant outside any function: the whole package
			holding = nil
			break
		}
		holding = append(holding, names...)
	}
	was, problem := mutantSet(l, c, l.ParseMutation, root, pkg, nil, holding)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	return judge.RefactorTests(missed, was)
}

// oldTestsKept: the edit to an existing test file keeps every old test and
// everything else in it (helpers, imports, comments) and at most adds tests
// (#94). Then no old check changed and no detected mutant can be lost;
// shared state a new test changes is left to todd ci (#102).
func oldTestsKept(l lang.Language, c Config, root, file, content string) (kept bool, problem string) {
	old, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) {
		return false, ""
	}
	if err != nil {
		return false, "todd could not read " + file + " (" + err.Error() + ")"
	}
	for _, read := range []func([]byte) (string, error){l.NonTests} {
		was, err1 := read(old)
		now, err2 := read([]byte(content))
		if err := errors.Join(err1, err2); err != nil {
			return false, "todd could not read " + file + " (" + err.Error() + ")"
		}
		if was != now {
			return false, ""
		}
	}
	was, err1 := l.Tests(old)
	now, err2 := l.Tests([]byte(content))
	if err := errors.Join(err1, err2); err != nil {
		return false, "todd could not read the tests in " + file + " (" + err.Error() + ")"
	}
	for name, src := range was {
		if now[name] != src {
			return false, ""
		}
	}
	return true, ""
}

// addsTests: the test edit keeps every old test of the file and everything
// else in it, or makes a new file, and adds at least one test (Q58, #97).
func addsTests(l lang.Language, c Config, root, file, content string) bool {
	old, err := os.ReadFile(filepath.Join(root, file))
	kept, _ := oldTestsKept(l, c, root, file, content) // a problem: checkRefactor denied the edit already
	was, _ := l.Tests(old)
	now, _ := l.Tests([]byte(content))
	return (kept || errors.Is(err, os.ErrNotExist)) && len(now) > len(was)
}

// covered names the functions of package pkg that the tests of file the
// edit changed or removed (as before it) run (#81, #298), or nil for the
// whole package: a new file, an edit to more than its tests (helpers other
// tests may use), no tests in it, or nothing covered.
func covered(l lang.Language, c Config, root, pkg, file, content string) (funcs []string, problem string) {
	old, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ""
	}
	if err != nil {
		return nil, "todd could not read " + file + " (" + err.Error() + ")"
	}
	was, err := l.NonTests(old)
	if err != nil {
		return nil, "todd could not read " + file + " (" + err.Error() + ")"
	}
	now, err := l.NonTests([]byte(content))
	if err != nil {
		return nil, "todd could not read the new " + file + " (" + err.Error() + ")"
	}
	if was != now {
		return nil, ""
	}
	tests, err := l.Tests(old)
	if err != nil {
		return nil, "todd could not read the tests in " + file + " (" + err.Error() + ")"
	}
	if len(tests) == 0 {
		return nil, ""
	}
	is, _ := l.Tests([]byte(content)) // parses: NonTests did
	var names []string
	for name, src := range tests {
		if is[name] != src {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	shadow, problem := shadowWith(root, nil, vendorOf(l)...)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	argv, profile := l.Coverage(pkg, names)
	_, exit, timedOut, err := run(c, shadow, c.testTimeout, argv)
	switch {
	case timedOut:
		return nil, "the coverage run took longer than TODD_TEST_TIMEOUT (" + c.testTimeout + ")"
	case err != nil:
		return nil, "todd could not run the coverage run (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
	case exit != 0:
		return nil, fmt.Sprintf("the coverage run failed (exit %d)", exit)
	}
	b, err := os.ReadFile(filepath.Join(shadow, profile))
	if err != nil {
		return nil, "todd could not read the coverage profile (" + err.Error() + ")"
	}
	funcs, err = l.Covered(shadow, pkg, b)
	if err != nil {
		return nil, "todd could not read the coverage profile (" + err.Error() + ")"
	}
	if len(funcs) == 0 {
		return nil, ""
	}
	return funcs, ""
}

// testOnlyRefactor judges a test edit in a package without production code
// (#180): its mutants are in the code the edited tests ran, in other
// packages. A mutant is lost if a test detected it before the edit and none
// does after it.
func testOnlyRefactor(l lang.Language, c Config, root, file, content string) judge.Verdict {
	cov, problem := testUnits(l, c, root, nil)
	targets, sources := ranTargets(l, root, cov, file, content)
	after := maps.Clone(sources)
	after[file] = content
	var missed, left []lang.Mutant
	if problem == "" {
		missed, problem = survivors(l, c, root, after, after, targets, func(lang.Mutant) bool {
			return true
		})
	}
	if problem == "" {
		left, problem = survivingAllTests(l, c, root, sources, missed)
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	lost, was := map[lang.Mutant]bool{}, map[lang.Mutant]bool{}
	for _, m := range missed {
		lost[m], was[m] = true, !slices.Contains(left, m)
	}
	return judge.RefactorTests(lost, was)
}

// ranTargets are the functions the tests the edit changed, removed or added
// ran (#298, #97), by package dir (all its package's tests if the edit changes more
// than tests: helpers other files may use), and the sources of their files.
func ranTargets(l lang.Language, root string, cov lang.CoverageMap, file, content string) (map[string]cycle.Target, map[string]string) {
	var pkg string
	for p, dir := range cov.Packages {
		if dir == filepath.ToSlash(filepath.Dir(file)) || dir == filepath.ToSlash(file) { // a PHP class maps to its file
			pkg = p
		}
	}
	var tests []string
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: no old tests, more than tests changed
	was, _ := l.NonTests(old)
	now, _ := l.NonTests([]byte(content))
	if was == now {
		named, _ := l.Tests(old)
		is, _ := l.Tests([]byte(content))
		for name, src := range named {
			if is[name] != src {
				tests = append(tests, name)
			}
		}
		for name := range is {
			if _, ok := named[name]; !ok {
				tests = append(tests, name) // added (#97)
			}
		}
	}
	targets, sources := map[string]cycle.Target{}, map[string]string{}
	for f, lines := range covcache.RanBy(cov.Units, pkg, tests) {
		if l.Classify(f) != lang.Production {
			continue // a test file the tests ran (#224): mutation mutates production code only
		}
		b, _ := os.ReadFile(filepath.Join(root, f)) // unreadable: the mutation run fails on it
		sources[f] = string(b)
		// Coverage counts lines in functions only, so each line has one.
		names, _ := l.ChangedFuncs(b, lines)
		dir := filepath.Dir(f)
		targets[dir] = cycle.Target{Funcs: append(targets[dir].Funcs, names...)}
	}
	return targets, sources
}

// parallel calls f(0..n-1), at most limit at a time.
func parallel(n, limit int, f func(i int)) {
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			f(i)
		}()
	}
	wg.Wait()
}

// listMutants are the mutants of package pkg in a shadow copy of root (with
// files set), only of the functions funcs unless nil; no test runs (#223).
func listMutants(l lang.Language, c Config, root string, files map[string]string, pkg string, funcs []string) ([]lang.Mutant, string) {
	set, problem := mutantSet(listing{l}, c, l.ParseMutation, root, pkg, files, funcs)
	return slices.Collect(maps.Keys(set)), problem
}

// listing is a language adapter whose mutation run only lists the mutants.
type listing struct{ lang.Language }

func (l listing) Mutation(dir string, funcs []string) ([]string, string) {
	return l.MutantList(dir, funcs)
}

// caught says for each mutant whether one of the units chosen for it fails
// with the mutant applied in a shadow copy of root (with files set) (Q71).
// A run stops at twice the unmutated run of all those units plus 10 s
// (#335; Q56 times only the test binary, these runs build it too): a
// mutant that hangs times out, which counts as caught.
func caught(l lang.Language, c Config, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
	out := make([]bool, len(mutants))
	if len(mutants) == 0 {
		return out, ""
	}
	var all []lang.Unit
	seen := map[[2]string]bool{}
	for _, m := range mutants {
		for _, u := range units(m) {
			if k := [2]string{u.Package, u.Test}; !seen[k] {
				seen[k] = true
				all = append(all, u)
			}
		}
	}
	start := time.Now()
	_, _, _ = unitsResult(l, c, root, files, all) // a problem shows again in the mutants' runs
	c.testTimeout = (2*time.Since(start) + 10*time.Second).Round(time.Second).String()
	problems := make([]string, len(mutants))
	limit := runtime.GOMAXPROCS(0)
	parallel(len(mutants), limit, func(i int) {
		m := mutants[i]
		set := map[string]string{}
		maps.Copy(set, files)
		file := filepath.Clean(m.File)
		src, ok := set[file]
		if !ok {
			b, _ := os.ReadFile(filepath.Join(root, file)) // unreadable: the diff does not apply
			src = string(b)
		}
		mutated, err := judge.ApplyDiff(src, m.Diff)
		if err != nil {
			problems[i] = fmt.Sprintf("todd could not apply the mutant %s:%d %s (%s)", m.File, m.Line, m.Mutator, err)
			return
		}
		set[file] = mutated
		r := mutantResult(problems, i, l, c, root, set, units, m)
		out[i] = r != lang.Green
	})
	for _, problem := range problems {
		if problem != "" {
			return nil, problem
		}
	}
	return out, ""
}

// mutantSet is the mutants parse reads from the report of the mutation
// tool's run on the production files of package pkg in a shadow copy of
// root (with files set); only the functions funcs unless nil. The report
// goes through the check's outcome cache: a call stored before does not
// run again; a call is stored only once its report reads, so a timeout, a
// failure or an unreadable report runs again (#350, Q74).
func mutantSet(l lang.Language, c Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	oc := c.outcomes.start(c)
	slices.Sort(funcs) // the same call, the same command (#347)
	command := func(string) []string {
		argv, _ := l.Mutation(pkg, funcs)
		return argv
	}
	if b, ok := oc.Report(files, command); ok {
		return mutantsIn(parse, b)
	}
	b, problem := mutationReport(l, c, root, pkg, files, funcs)
	if problem != "" {
		return nil, problem
	}
	set, problem := mutantsIn(parse, b)
	if problem == "" {
		oc.PutReport(files, command, b)
	}
	return set, problem
}

// mutationReport is the report of mutantSet's tool run.
func mutationReport(l lang.Language, c Config, root, pkg string, files map[string]string, funcs []string) ([]byte, string) {
	shadow, problem := shadowWith(root, files, vendorOf(l)...)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	argv, report := l.Mutation(pkg, funcs)
	path := filepath.Join(shadow, report)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, "todd could not clear the mutation report (" + err.Error() + ")"
	}
	limit, err := time.ParseDuration(c.mutationTimeout)
	if err != nil {
		return nil, "TODD_MUTATION_TIMEOUT: " + err.Error()
	}
	// The tool has no limit of its own for the whole run: stop it at the limit.
	_, exit, timedOut, err := runWithin(c, shadow, limit, argv)
	var failed errTestCommand
	switch {
	case timedOut:
		return nil, "the mutation run took longer than TODD_MUTATION_TIMEOUT (" + c.mutationTimeout + ")"
	case errors.As(err, &failed):
		return nil, fmt.Sprintf("the mutation tool failed (exit %d): %s", failed.exit, failed.stderr)
	case err != nil:
		return nil, "todd could not run the mutation tool (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
	case exit != 0:
		return nil, fmt.Sprintf("the mutation tool failed (exit %d)", exit)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, "todd could not read the mutation report (" + err.Error() + ")"
	}
	return b, ""
}

// mutantsIn are the mutants parse reads from report b.
func mutantsIn(parse func([]byte) ([]lang.Mutant, error), b []byte) (map[lang.Mutant]bool, string) {
	mutants, err := parse(b)
	if err != nil {
		return nil, "todd could not read the mutation report (" + err.Error() + ")"
	}
	set := map[lang.Mutant]bool{}
	for _, m := range mutants {
		set[m] = true
	}
	return set, ""
}

// testResult runs the tests in dir (only units unless nil). problem says
// why the tests could not run, or is "".
func testResult(l lang.Language, c Config, dir string, units []lang.Unit) (r lang.Result, cause, problem string) {
	r, cause, _, problem = testRun(l, c, dir, units)
	return r, cause, problem
}

// testRun is testResult and the test command's stdout.
func testRun(l lang.Language, c Config, dir string, units []lang.Unit) (r lang.Result, cause string, stdout []byte, problem string) {
	result, cause, stdout, err := runTests(l, c, dir, units)
	var failed errTestCommand
	if errors.As(err, &failed) {
		return 0, "", nil, failed.Error() + ": check TODD_EXEC and that Docker or the toolchain runs"
	}
	if err != nil {
		return 0, "", nil, "todd could not run the tests (" + err.Error() + "): check that the toolchain is installed and on PATH"
	}
	return result, cause, stdout, ""
}

type Config struct {
	testTimeout     string
	mutationTimeout string   // the whole mutation run
	deadline        string   // the whole check (#82)
	execPrefix      string   // put in front of every command todd runs; "" = host
	env             []string // KEY=VALUE added to every command todd runs
	metrics         string   // file each tool run appends a JSON line to (#75); "" = none
	cache           string   // the outcome store's directory (#348); "" = in the user cache dir
	log             string   // a second such file, for the hook to show; "" = none
	// until is the deadline from the start of the check; zero outside one.
	until time.Time
	stdin []byte // of the commands run with this config, e.g. a parse (#305)
	// outcomes is the check's outcome cache; nil outside one.
	outcomes *outcomeCache
	// unitTimeout is the test runner's own timeout for a run of units; ""
	// = testTimeout (#396).
	unitTimeout string
}

// unitsLimit is c for a pass-2 run of units: the test runner stops at twice
// their times in the coverage map plus 10 s (#396), as caught's limit (#335)
// but without a timing run. The watchdog follows that limit when it is
// longer than the plain timeout. A unit the map has not timed keeps the
// plain timeout.
func unitsLimit(c Config, units []lang.Unit) Config {
	var sum time.Duration
	for _, u := range units {
		if u.Elapsed <= 0 {
			return c
		}
		sum += u.Elapsed
	}
	limit := (2*sum + 10*time.Second).Round(time.Second)
	c.unitTimeout = limit.String()
	if plain, _ := time.ParseDuration(c.testTimeout); limit > plain {
		c.testTimeout = c.unitTimeout
	}
	return c
}

// LogTo returns c that also appends its metrics lines to file.
func (c Config) LogTo(file string) Config {
	c.log = file
	return c
}

// LoadConfig reads the config from the process env (later also from
// todd.yaml).
func LoadConfig() Config {
	return ConfigFrom([]string{
		"TODD_TEST_TIMEOUT=" + os.Getenv("TODD_TEST_TIMEOUT"),
		"TODD_MUTATION_TIMEOUT=" + os.Getenv("TODD_MUTATION_TIMEOUT"),
		"TODD_EXEC=" + os.Getenv("TODD_EXEC"),
		"TODD_DEADLINE=" + os.Getenv("TODD_DEADLINE"),
		"TODD_METRICS=" + os.Getenv("TODD_METRICS"),
		"TODD_CACHE=" + os.Getenv("TODD_CACHE"),
	})
}

// ConfigFrom builds the config from KEY=VALUE pairs as an env holds them
// (#174): TODD_* set the config (empty = default), every other pair goes
// to each command todd runs.
func ConfigFrom(kvs []string) Config {
	c := Config{testTimeout: "5m", mutationTimeout: "4m", deadline: "9m"}
	for _, kv := range kvs {
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "TODD_TEST_TIMEOUT":
			c.testTimeout = cmp.Or(v, c.testTimeout)
		case "TODD_MUTATION_TIMEOUT":
			c.mutationTimeout = cmp.Or(v, c.mutationTimeout)
		case "TODD_DEADLINE":
			c.deadline = cmp.Or(v, c.deadline)
		case "TODD_EXEC":
			c.execPrefix = v
		case "TODD_METRICS":
			c.metrics = v
		case "TODD_CACHE":
			c.cache = v
		default:
			c.env = append(c.env, kv)
		}
	}
	return c
}

// errTestCommand: the test command exited non-zero and printed nothing on
// stdout, so no tests ran (e.g. Docker unreachable).
type errTestCommand struct {
	exit   int
	stderr string
}

func (e errTestCommand) Error() string {
	return fmt.Sprintf("test command failed (exit %d): %s", e.exit, e.stderr)
}

// Watchdog: todd kills a command this long after its timeout, so a hang
// outside the test runner never reaches the hook timeout.
const watchdogGrace = 10 * time.Second

const killGrace = 3 * time.Second // SIGTERM, then SIGKILL

// runTests runs the language's test command (only units unless nil),
// behind the exec prefix, from the project root and returns its result and
// stdout.
func runTests(l lang.Language, c Config, root string, units []lang.Unit) (lang.Result, string, []byte, error) {
	argv := l.TestCommand(c.testTimeout)
	if units != nil {
		argv = l.UnitsCommand(cmp.Or(c.unitTimeout, c.testTimeout), units)
	}
	stdout, _, timedOut, err := run(c, root, c.testTimeout, argv)
	if timedOut {
		return lang.Amber, "timeout", nil, nil
	}
	if err != nil {
		return 0, "", nil, err
	}
	r, cause := l.Parse(stdout)
	return r, cause, stdout, nil
}

// writeFiles writes files (relative path -> content) into dir.
func writeFiles(dir string, files map[string][]byte) error {
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// run runs a test command like runWithin, the watchdog grace on top of
// timeout: the test runner stops itself at timeout.
func run(c Config, dir, timeout string, argv []string) (stdout []byte, exit int, timedOut bool, err error) {
	limit, err := time.ParseDuration(timeout)
	if err != nil {
		return nil, 0, false, fmt.Errorf("timeout %q: %w", timeout, err)
	}
	return runWithin(c, dir, limit+watchdogGrace, argv)
}

// runWithin runs argv behind the exec prefix from dir and returns its
// stdout and exit code. timedOut: killed after limit.
func runWithin(c Config, dir string, limit time.Duration, argv []string) (stdout []byte, exit int, timedOut bool, err error) {
	if !c.until.IsZero() {
		limit = min(limit, time.Until(c.until)) // the check's deadline (#82)
	}
	start := time.Now()
	defer func() {
		code := exit
		var tc errTestCommand
		if errors.As(err, &tc) {
			code = tc.exit
		} else if err != nil {
			code = -1 // never started or never waited for: no exit code
		}
		logRun(c, argv, time.Since(start), code, timedOut)
	}()
	line := strings.TrimSpace(c.execPrefix + " " + shellQuote(argv))
	cmd := exec.Command("/bin/sh", "-c", line)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(c.stdin)
	// Never the caller's coverage dir: todd may itself run under coverage (#171).
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "GOCOVERDIR=") }), c.env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // own group: kill all children
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Start(); err != nil {
		return nil, 0, false, fmt.Errorf("%s: %w", line, err)
	}
	done := make(chan struct{})
	go func() { err = cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(limit):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(killGrace):
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			<-done
		}
		return nil, 0, true, nil
	}
	var failed *exec.ExitError
	if err != nil && !errors.As(err, &failed) {
		return nil, 0, false, fmt.Errorf("%s: %w", line, err)
	}
	if failed == nil {
		return out.Bytes(), 0, false, nil
	}
	if len(bytes.TrimSpace(out.Bytes())) == 0 {
		return nil, 0, false, errTestCommand{failed.ExitCode(), tail(stderr.String(), 3)}
	}
	return out.Bytes(), failed.ExitCode(), false, nil
}

// shellQuote joins argv for sh, single-quoting every word.
func shellQuote(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(q, " ")
}

// tail returns the last n non-empty lines of s, joined by " | ".
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
