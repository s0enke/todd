package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "result" {
		printResult(golang.Go{}, os.Args[2])
		return
	}
	if len(os.Args) == 4 && os.Args[1] == "check" {
		v := denied("todd-error", "todd could not read the new content from stdin")
		if content, err := io.ReadAll(os.Stdin); err == nil {
			v = check(golang.Go{}, os.Args[2], os.Args[3], string(content))
		}
		_ = json.NewEncoder(os.Stdout).Encode(v)
		return
	}
	switch strings.Join(os.Args[1:], " ") {
	case "hook pre":
	case "hook post", "hook stop":
		return // no rules yet: allow
	default:
		fmt.Fprintln(os.Stderr, "usage: todd hook pre|post|stop  (Claude hook JSON on stdin)\n       todd result <dir>  (test result as JSON)\n       todd check <dir> <file>  (new content on stdin; verdict as JSON)")
		os.Exit(2)
	}

	var in struct {
		ToolName  string    `json:"tool_name"`
		ToolInput toolInput `json:"tool_input"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		deny("todd-error", "todd could not parse the hook input ("+err.Error()+"): check the todd hook configuration")
		return
	}

	switch in.ToolName {
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
	default:
		return // not a file edit: allowed
	}

	// Claude shim: turn the edit into file + new content, then ask the core.
	var language lang.Language = golang.Go{}
	if language.Classify(in.ToolInput.FilePath) == lang.Other {
		return // docs, config: allowed
	}
	root := projectRoot(in.ToolInput.FilePath, language.Manifest())
	if root == "" {
		return // not in any project: allowed
	}
	rel, err := filepath.Rel(root, in.ToolInput.FilePath)
	if err != nil {
		deny("todd-error", "todd could not place the edited file in the project ("+err.Error()+")")
		return
	}
	before, err := os.ReadFile(in.ToolInput.FilePath)
	if err != nil && (in.ToolName != "Write" || !errors.Is(err, os.ErrNotExist)) {
		deny("todd-error", "todd could not read the edited file ("+err.Error()+")")
		return
	}
	after, err := applyTool(in.ToolName, string(before), in.ToolInput)
	if err != nil {
		deny("edit-not-applicable", "todd could not apply the edit ("+err.Error()+"): check the edit")
		return
	}
	if v := check(language, root, rel, after); v.Verdict == "deny" {
		deny(v.Cause, v.Reason)
	}
}

// verdict is todd's decision on one proposed file change.
type verdict struct {
	Verdict string `json:"verdict"` // allow or deny
	Cause   string `json:"cause"`
	Reason  string `json:"reason,omitempty"`
}

func allow(cause string) verdict          { return verdict{"allow", cause, ""} }
func denied(cause, reason string) verdict { return verdict{"deny", cause, reason} }

// check is todd's harness-free core: may file (relative to the project
// root) get this new content? The project is never changed.
func check(l lang.Language, root, file, content string) verdict {
	if !filepath.IsLocal(file) {
		return denied("todd-error", "the file "+file+" is not inside the project "+root)
	}
	switch l.Classify(file) {
	case lang.Other:
		return allow("other")
	case lang.Test:
		return checkTest(l, root, file, content)
	}
	result, cause, problem := shadowResult(l, root, nil)
	switch {
	case problem != "":
		return denied("todd-error", problem)
	case result == lang.Red:
		return checkRed(l, root, file, content)
	case result == lang.Unscaffolded:
		return checkScaffold(l, root, file, content)
	case result == lang.Amber && noRed(cause):
		return denied("amber/"+cause, "tests broke without an assertion failure, not red: make a test fail on an assertion before changing production code")
	case result == lang.Amber:
		return checkAmber(l, root, file, content)
	}
	return denied("green", "no failing test: write a failing test before changing production code")
}

// checkRed judges a production edit on a red tree (#7): allowed, unless it
// turns the tests green while a line it changed has a mutant no test
// detects (or no test runs): then it does more than the tests demand.
func checkRed(l lang.Language, root, file, content string) verdict {
	start := time.Now()
	result, _, problem := shadowResult(l, root, map[string]string{file: content})
	switch {
	case problem != "":
		return denied("todd-error", problem)
	case result != lang.Green:
		return allow("red")
	}
	perMutant := time.Since(start)*3/2 + 5*time.Second
	// Every production file changed since HEAD, not only this one: the
	// others may have changed while the tests stayed red (#134).
	files := changedProduction(l, root, file, content)
	lines := map[string]map[int]bool{}
	pkgs := map[string]bool{}
	for f, c := range files {
		changed, problem := changedLines(root, f, c)
		if problem != "" {
			return denied("todd-error", problem)
		}
		lines[f], pkgs[filepath.Dir(f)] = changed, true
	}
	var left []lang.Mutant
	for pkg := range pkgs {
		survivors, problem := mutantSet(l, l.ParseSurvivors, root, pkg, map[string]string{file: content}, perMutant, nil)
		if problem != "" {
			return denied("todd-error", problem)
		}
		for m := range survivors {
			changed, ok := lines[filepath.Clean(m.File)]
			if ok && (changed == nil || changed[m.Line]) {
				left = append(left, m)
			}
		}
	}
	if len(left) != 0 {
		left, problem = survivingAllTests(l, root, files, left)
	}
	if problem != "" {
		return denied("todd-error", "the second mutation pass failed, which should not happen as the runs before it worked: "+problem)
	}
	if len(left) == 0 {
		return allow("red")
	}
	sort.Slice(left, func(i, j int) bool {
		if left[i].Line != left[j].Line {
			return left[i].Line < left[j].Line
		}
		return left[i].Mutator < left[j].Mutator
	})
	var named []string
	for _, m := range left[:min(len(left), maxListed)] {
		named = append(named, fmt.Sprintf("%s:%d %s", m.File, m.Line, m.Mutator))
	}
	list := strings.Join(named, ", ")
	if len(left) > maxListed {
		list += fmt.Sprintf(" and %d more", len(left)-maxListed)
	}
	return denied("over-implemented", "this edit does more than the tests demand: no test detects "+list+": delete that code or first write a test that needs it")
}

// maxListed is how many surviving mutants a deny names.
const maxListed = 10

// changedProduction maps each production file that differs from git HEAD
// or is new and not ignored (as on disk; without git or a HEAD: none) to its
// content, and file to the new content.
func changedProduction(l lang.Language, root, file, content string) map[string]string {
	var out []byte
	for _, args := range [][]string{
		{"diff", "--name-only", "--relative", "-z", "HEAD"},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		git := exec.Command("git", args...)
		git.Dir = root
		names, _ := git.Output()
		out = append(out, names...)
	}
	files := map[string]string{}
	for _, name := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		name = filepath.FromSlash(name)
		if l.Classify(name) != lang.Production {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(root, name)); err == nil {
			files[name] = string(b)
		}
	}
	files[filepath.Clean(file)] = content
	return files
}

// changedLines are the lines of file that content changes against the file
// at git HEAD (the last commit counts as green, Q57), or nil for all lines
// when HEAD has no such file.
func changedLines(root, file, content string) (map[int]bool, string) {
	show := exec.Command("git", "show", "HEAD:"+filepath.ToSlash(file))
	show.Dir = root
	head, err := show.Output()
	if err != nil {
		return nil, ""
	}
	dir, err := os.MkdirTemp("", "todd-diff-")
	if err != nil {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	defer func() { _ = os.RemoveAll(dir) }()
	a, b := filepath.Join(dir, "head"), filepath.Join(dir, "new")
	if err := errors.Join(os.WriteFile(a, head, 0o600), os.WriteFile(b, []byte(content), 0o600)); err != nil {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	// Exit 1 means the files differ.
	out, err := exec.Command("git", "diff", "--no-index", "--unified=0", "--no-color", a, b).Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	changed := map[int]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		// Hunk header: @@ -old[,n] +new[,n] @@
		if !strings.HasPrefix(line, "@@ ") {
			continue
		}
		var from, n int
		span := strings.Fields(line)[2][1:]
		if _, err := fmt.Sscanf(span, "%d,%d", &from, &n); err != nil {
			n = 1
			if _, err := fmt.Sscanf(span, "%d", &from); err != nil {
				return nil, "todd could not read the diff of " + file + " (" + line + ")"
			}
		}
		for i := range n {
			changed[from+i] = true
		}
	}
	return changed, ""
}

// survivingAllTests keeps the mutants that the project's tests do not
// detect either, with files (path -> content) in place and each mutant
// applied to its file. Mutation runs only the tests of the mutated package;
// tests elsewhere, e.g. of a binary they build, may detect a mutant (#118).
// Each mutant meets only the tests that ran its line; a line no test ran
// survives without a run. A mutant in an embedded file meets all tests: a
// copy of it may run where coverage cannot see. At most GOMAXPROCS runs at
// a time (default: one per CPU).
func survivingAllTests(l lang.Language, root string, files map[string]string, mutants []lang.Mutant) ([]lang.Mutant, string) {
	cov, problem := testUnits(l, root, files)
	if problem != "" {
		return nil, problem
	}
	survives := make([]bool, len(mutants))
	problems := make([]string, len(mutants))
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, m := range mutants {
		wg.Add(1)
		go func() {
			defer wg.Done()
			covering := coveringUnits(cov.Units, m)
			switch {
			case slices.Contains(cov.Embedded, filepath.Clean(m.File)):
				covering = nil // all tests
			case len(covering) == 0:
				survives[i] = true
				return
			}
			slots <- struct{}{}
			defer func() { <-slots }()
			mutated, err := applyDiff(files[filepath.Clean(m.File)], m.Diff)
			if err != nil {
				problems[i] = fmt.Sprintf("todd could not apply the mutant %s:%d %s (%s)", m.File, m.Line, m.Mutator, err)
				return
			}
			set := maps.Clone(files)
			set[filepath.Clean(m.File)] = mutated
			result, _, problem := unitsResult(l, root, set, covering)
			problems[i], survives[i] = problem, result == lang.Green
		}()
	}
	wg.Wait()
	var left []lang.Mutant
	for i, m := range mutants {
		if problems[i] != "" {
			return nil, problems[i]
		}
		if survives[i] {
			left = append(left, m)
		}
	}
	return left, ""
}

// testUnits runs each test unit alone with coverage in a shadow copy of
// root (with files set) and returns the code each one ran. Any failure is
// one problem: the map is all or nothing.
func testUnits(l lang.Language, root string, files map[string]string) (lang.CoverageMap, string) {
	shadow, problem := shadowWith(root, files)
	if problem != "" {
		return lang.CoverageMap{}, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	c := loadConfig()
	a := l.Units(c.testTimeout)
	werr := writeFiles(shadow, a.Files)
	stdout, _, _, err := run(c, shadow, c.testTimeout, a.Argv)
	cov, perr := l.ParseUnits(stdout)
	if err := errors.Join(werr, err, perr); err != nil {
		return lang.CoverageMap{}, "todd could not build the coverage map (" + err.Error() + ")"
	}
	return cov, ""
}

// coveringUnits are the units that ran the line of mutant m.
func coveringUnits(units []lang.Unit, m lang.Mutant) []lang.Unit {
	var out []lang.Unit
	for _, u := range units {
		if u.Failed || ranLine(u.Ran, m) {
			out = append(out, u)
		}
	}
	return out
}

// ranLine says whether blocks hold the line of mutant m.
func ranLine(blocks []lang.Block, m lang.Mutant) bool {
	for _, b := range blocks {
		if filepath.Clean(b.File) == filepath.Clean(m.File) && b.From <= m.Line && m.Line <= b.To {
			return true
		}
	}
	return false
}

// applyDiff applies a unified diff (a mutant's diff) to src. Context and
// removed lines must match src.
func applyDiff(src, diff string) (string, error) {
	lines := strings.SplitAfter(src, "\n")
	var out []string
	next, inHunk := 0, false // next: first line of src not yet used
	for _, d := range strings.SplitAfter(diff, "\n") {
		switch {
		case strings.HasPrefix(d, "@@ "):
			// Hunk header: @@ -old[,n] +new[,n] @@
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

// noRed: amber in which no test can say red (no tests, or they hang), so
// production edits may not pass through it (#76).
func noRed(cause string) bool { return cause == "zero-tests" || cause == "timeout" }

// checkAmber judges a production edit on an amber tree (#76): it may pass
// through amber from broken code, but not end green, which skips red.
func checkAmber(l lang.Language, root, file, content string) verdict {
	result, cause, problem := shadowResult(l, root, map[string]string{file: content})
	switch {
	case problem != "":
		return denied("todd-error", problem)
	case result == lang.Green:
		return denied("amber-passes", "this edit takes the tests from amber straight to green, so red was skipped: first fix the build so a test fails on an assertion, then make it pass")
	case result == lang.Amber && noRed(cause):
		return denied("amber/"+cause, "after this edit the tests broke without an assertion failure and no test can say red: keep a test able to fail on an assertion")
	}
	return allow("amber")
}

// checkScaffold judges a production edit on an unscaffolded tree (#44): it
// is allowed if the tests end red or still unscaffolded.
func checkScaffold(l lang.Language, root, file, content string) verdict {
	result, cause, problem := shadowResult(l, root, map[string]string{file: content})
	switch {
	case problem != "":
		return denied("todd-error", problem)
	case result == lang.Red, result == lang.Unscaffolded:
		return allow("unscaffolded")
	case result == lang.Amber:
		return denied("amber/"+cause, "after this scaffold the tests broke without an assertion failure: a scaffold may only add or fix what the tests use")
	}
	return denied("scaffold-passes", "the scaffold makes the tests pass, so red was skipped: pick an example whose answer is not the stub's value, or stub another literal")
}

// shadowWith copies root to a new shadow copy, with each of files (relative
// path -> content) set. The caller removes it.
func shadowWith(root string, files map[string]string) (shadow, problem string) {
	shadow, err := shadowCopy(root)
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
// path -> content) set. The project is never changed.
func shadowResult(l lang.Language, root string, files map[string]string) (r lang.Result, cause, problem string) {
	return unitsResult(l, root, files, nil)
}

// unitsResult is shadowResult for only these test units, or all if nil.
func unitsResult(l lang.Language, root string, files map[string]string, units []lang.Unit) (r lang.Result, cause, problem string) {
	shadow, problem := shadowWith(root, files)
	if problem != "" {
		return 0, "", problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	return testResult(l, shadow, true, units)
}

// checkTest applies a test change in a shadow copy and allows it if the
// tests there end red or unscaffolded, or pass as a refactor step.
func checkTest(l lang.Language, root, file, content string) verdict {
	result, cause, problem := shadowResult(l, root, map[string]string{file: content})
	switch {
	case problem != "":
		return denied("todd-error", problem)
	case result == lang.Red:
		return checkRed(l, root, file, content)
	case result == lang.Unscaffolded:
		return allow("unscaffolded")
	case result == lang.Amber:
		return denied("amber/"+cause, "after this test edit the tests broke without an assertion failure, not red: the new test must fail on an assertion")
	}
	return checkRefactor(l, root, file, content)
}

// checkRefactor judges a test edit after which the tests pass (#12): a
// refactor step if they passed before too and still detect every mutant
// they detected before (production files of the test file's package).
func checkRefactor(l lang.Language, root, file, content string) verdict {
	start := time.Now()
	before, _, problem := shadowResult(l, root, nil)
	switch {
	case problem != "":
		return denied("todd-error", problem)
	case before != lang.Green:
		return denied("test-passes", "test passes without new code: a new or changed test must fail on an assertion first")
	}
	kept, problem := oldTestsKept(l, root, file, content)
	switch {
	case problem != "":
		return denied("todd-error", problem)
	case kept:
		return allow("refactor")
	}
	// A mutant's tests may take this long, then it counts as detected
	// (Stryker: timeoutFactor 1.5, timeoutMS 5000).
	perMutant := time.Since(start)*3/2 + 5*time.Second
	pkg := filepath.Dir(file)
	entries, err := os.ReadDir(filepath.Join(root, pkg))
	if err != nil {
		return denied("todd-error", "todd could not list the package of "+file+" ("+err.Error()+")")
	}
	production := false
	for _, e := range entries {
		production = production || (!e.IsDir() && l.Classify(e.Name()) == lang.Production)
	}
	if !production {
		return denied("no-production-code", "the package of "+file+" has no production code, so no mutants show whether this edit weakens the tests (cross-package tests: #74): test refactors here are not judged yet")
	}
	funcs, problem := covered(l, root, pkg, file, content)
	if problem != "" {
		return denied("todd-error", problem)
	}
	type mutationRun struct {
		detected map[lang.Mutant]bool
		problem  string
	}
	previous := make(chan mutationRun, 1) // before the edit, alongside the run after it
	go func() {
		set, problem := mutantSet(l, l.ParseMutation, root, pkg, nil, perMutant, funcs)
		previous <- mutationRun{set, problem}
	}()
	now, problem := mutantSet(l, l.ParseMutation, root, pkg, map[string]string{file: content}, perMutant, funcs)
	was := <-previous
	for _, p := range []string{was.problem, problem} {
		if p != "" {
			return denied("todd-error", p)
		}
	}
	var lost []string
	for m := range was.detected {
		if !now[m] {
			lost = append(lost, fmt.Sprintf("%s:%d %s", m.File, m.Line, m.Mutator))
		}
	}
	if len(lost) > 0 {
		sort.Strings(lost)
		return denied("test-weakened", "after this test edit the tests no longer detect "+strings.Join(lost, ", ")+": keep the checks that detected these mutants")
	}
	return allow("refactor")
}

// oldTestsKept: the edit to an existing test file keeps every old test and
// everything else in it (helpers, imports, comments) and at most adds tests
// (#94). Then no old check changed and no detected mutant can be lost;
// shared state a new test changes is left to todd ci (#102).
func oldTestsKept(l lang.Language, root, file, content string) (kept bool, problem string) {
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

// covered names the functions of package pkg that the tests of file (its
// content before the edit) run (#81), or nil for the whole package: a new
// file, an edit to more than its tests (helpers other tests may use), no
// tests in it, or nothing covered.
func covered(l lang.Language, root, pkg, file, content string) (funcs []string, problem string) {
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
	names := make([]string, 0, len(tests))
	for name := range tests {
		names = append(names, name)
	}
	sort.Strings(names)
	shadow, problem := shadowWith(root, nil)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	c := loadConfig()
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

// mutantSet runs the mutation tool on the production files of package pkg
// in a shadow copy of root (with files set) and returns the mutants parse
// reads from its report, each mutant's tests given perMutant; only the
// functions funcs unless nil.
func mutantSet(l lang.Language, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, perMutant time.Duration, funcs []string) (map[lang.Mutant]bool, string) {
	shadow, problem := shadowWith(root, files)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	c := loadConfig()
	argv, report := l.Mutation(pkg, perMutant, funcs)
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

// testResult runs the tests in dir (only units unless nil). In a shadow
// copy it also analyses an amber result (the analysis writes files).
// problem says why the tests could not run, or is "".
func testResult(l lang.Language, dir string, shadow bool, units []lang.Unit) (r lang.Result, cause, problem string) {
	c := loadConfig()
	result, cause, stdout, err := runTests(l, c, dir, units)
	if a := l.Analysis(stdout); err == nil && shadow && result == lang.Amber && a != nil {
		result, cause, err = analyze(l, c, dir, a)
	}
	var failed errTestCommand
	if errors.As(err, &failed) {
		return 0, "", failed.Error() + ": check TODD_EXEC and that Docker or the toolchain runs"
	}
	if err != nil {
		return 0, "", "todd could not run the tests (" + err.Error() + "): check that the toolchain is installed and on PATH"
	}
	return result, cause, ""
}

// printResult prints the test result of the project at dir as JSON. The
// tests run in a shadow copy, so the analysis never touches the project.
// A problem goes to stderr as the hook's reason, exit 1.
func printResult(l lang.Language, dir string) {
	problem := ""
	shadow, err := shadowCopy(dir)
	if err != nil {
		problem = "todd could not copy the project (" + err.Error() + ")"
	} else {
		var r lang.Result
		var cause string
		r, cause, problem = testResult(l, shadow, true, nil)
		_ = os.RemoveAll(shadow)
		if problem == "" {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]string{"result": r.String(), "cause": cause})
			return
		}
	}
	fmt.Fprintln(os.Stderr, "todd-error: "+problem)
	os.Exit(1)
}

type config struct {
	testTimeout     string
	mutationTimeout string // the whole mutation run
	execPrefix      string // put in front of every command todd runs; "" = host
}

// loadConfig is the one place config is read (later also from todd.yaml).
func loadConfig() config {
	c := config{
		testTimeout:     os.Getenv("TODD_TEST_TIMEOUT"),
		mutationTimeout: os.Getenv("TODD_MUTATION_TIMEOUT"),
		execPrefix:      os.Getenv("TODD_EXEC"),
	}
	if c.testTimeout == "" {
		c.testTimeout = "5m"
	}
	if c.mutationTimeout == "" {
		c.mutationTimeout = "4m"
	}
	return c
}

// projectRoot is the nearest folder above file holding manifest, or "".
func projectRoot(file, manifest string) string {
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, manifest)); err == nil {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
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
const (
	watchdogGrace = 10 * time.Second
	killGrace     = 3 * time.Second // SIGTERM, then SIGKILL
)

// runTests runs the language's test command (only units unless nil),
// behind the exec prefix, from the project root and returns its result and
// stdout.
func runTests(l lang.Language, c config, root string, units []lang.Unit) (lang.Result, string, []byte, error) {
	argv := l.TestCommand(c.testTimeout)
	if units != nil {
		argv = l.UnitsCommand(c.testTimeout, units)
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

// analyze writes the analysis files into dir, runs it and returns its result.
func analyze(l lang.Language, c config, dir string, a *lang.Analysis) (lang.Result, string, error) {
	if err := writeFiles(dir, a.Files); err != nil {
		return 0, "", err
	}
	stdout, _, timedOut, err := run(c, dir, c.testTimeout, a.Argv)
	if timedOut {
		return lang.Amber, "timeout", nil
	}
	if err != nil {
		return 0, "", fmt.Errorf("analysis of the amber result: %w", err)
	}
	return l.ParseAnalysis(stdout)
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
func run(c config, dir, timeout string, argv []string) (stdout []byte, exit int, timedOut bool, err error) {
	limit, err := time.ParseDuration(timeout)
	if err != nil {
		return nil, 0, false, fmt.Errorf("timeout %q: %w", timeout, err)
	}
	return runWithin(c, dir, limit+watchdogGrace, argv)
}

// runWithin runs argv behind the exec prefix from dir and returns its
// stdout and exit code. timedOut: killed after limit.
func runWithin(c config, dir string, limit time.Duration, argv []string) (stdout []byte, exit int, timedOut bool, err error) {
	line := strings.TrimSpace(c.execPrefix + " " + shellQuote(argv))
	cmd := exec.Command("/bin/sh", "-c", line)
	cmd.Dir = dir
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

// deny writes a Claude PreToolUse deny decision. The reason starts with the
// cause code, so tools compare the code, never the prose. Exit code stays 0.
// If stdout fails, exit 2 (blocking error) so the edit is still denied.
func deny(cause, prose string) {
	reason := cause + ": " + prose
	err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, reason)
		os.Exit(2)
	}
}
