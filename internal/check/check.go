package check

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/start"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// Check is todd's harness-free core: may file (relative to the project
// root) get this new content? The project is never changed. A check that
// takes longer than TODD_DEADLINE is denied, so it ends before the hook's
// timeout lets the edit through unjudged (#82). A deny of the file's
// content in HEAD is an allow (#1575, ADR 0012): each tree has a way out.
// The final verdict decides the seen tree (#1700).
func Check(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) (verdict judge.Verdict) {
	defer func(start time.Time) {
		if c.Outcomes != nil { // the check got as far as its outcome cache
			lookups, took := c.Outcomes.Lookups()
			c.LogLine("store lookups", "lookups", lookups, "ms", took.Milliseconds()) // the key's cost (#1591)
		}
		loads, loading := c.Listings.Loads() // of the type checker (#2234)
		c.LogLine("check", "file", file, "verdict", verdict.Verdict, "cause", verdict.Cause, "ms", time.Since(start).Milliseconds(), "mutants_off", c.MutantsOff, "bindings_loads", loads, "bindings_ms", loading.Milliseconds())
	}(time.Now())
	if l == nil {
		return judge.Denied("todd-error", "todd found no project root at or above "+root+": run todd inside a project (a go.mod marks one)")
	}
	if c.Bad != nil {
		return judge.Denied("todd-error", c.Bad.Error())
	}
	c = runner.ForEdit(vcs, c, l, root)
	after := c.After
	if after == nil {
		after = time.After
	}
	late := judge.Denied("todd-error", "the check took longer than TODD_DEADLINE ("+c.Deadline.String()+"): try the edit again, finished runs are kept; if it ends here again, tell the maintainer")
	type answer struct {
		v    judge.Verdict
		read readTree
	}
	edit := make(chan answer, 1)
	go func() {
		v, read := judgeEdit(broker, kept, vcs, l, c, root, file, content)
		edit <- answer{v, read}
	}()
	var a answer
	select {
	case a = <-edit:
		if time.Now().After(c.Until) {
			late.Start = a.v.Start // the next check makes no start that could name it
			a.v = late
		}
	case <-after(backstop(c)): // work in todd's own process past the deadline (#1775)
		a.v = late
	}
	v := headHint(vcs, l, committedOr(vcs, l, a.v, root, file, content), root).WithStart(a.v.Start)
	if a.read.accepted {
		c.Read = a.read.files
		start.After(vcs, l, c, root, file, content, v.Verdict == "allow")
	}
	return v
}

// backstop is how long Check waits for the edit check (Q141): to the
// deadline, then a tool run's stop, its kill grace and then its pipe grace,
// plus 1 s (8 s past the deadline by default). A stopped tool run is gone
// by then and ends by its own path; the backstop ends work in todd's own
// process.
func backstop(c runner.Config) time.Duration {
	kill, pipe := c.Graces()
	return time.Until(c.Until) + kill + pipe + time.Second
}

// headHint adds to a test-passes deny the way back to the last commit
// (#1575, ADR 0012): the test files git can put back to HEAD.
func headHint(vcs vcs.VCS, l lang.Language, v judge.Verdict, root string) judge.Verdict {
	if v.Cause != "test-passes" {
		return v
	}
	var tests []string
	for _, f := range vcs.OffHead(root) {
		if l.Classify(filepath.FromSlash(f)) == lang.Test {
			tests = append(tests, f)
		}
	}
	if len(tests) == 0 {
		return v
	}
	v.Reason += ". Or go back to the last commit: git checkout HEAD -- " + strings.Join(tests, " ") + "; a Write of a file's content in HEAD is allowed (#1575)"
	return v
}

// committedOr is v, or, where v denies giving a code file its content in
// HEAD, the allow committed-content: it moves no last green, and its reason
// says what the check said. A file outside the project, or one the
// .toddignore hides, keeps the deny: that guards the guard, also where the
// deadline deny took its cause's place (roborev 1777).
func committedOr(vcs vcs.VCS, l lang.Language, v judge.Verdict, root, file, content string) judge.Verdict {
	if v.Verdict != "deny" || !filepath.IsLocal(file) || l.Classify(file) == lang.Other {
		return v
	}
	if head, err := vcs.File(root, "HEAD", file); err != nil || string(head) != content || toddignore.Hides(vcs, root, file) {
		return v
	}
	a := judge.Allow("committed-content")
	a.Reason = "the check said " + v.Cause + ": " + v.Reason + "; the last green did not move"
	return a
}

// CheckTreeOf is CheckTree of tree, a git tree-ish such as the staged tree
// (git write-tree), against base (#280): in a temp dir that git writes
// tree's files into (#978). The project at root and its repo are never
// changed.
func CheckTreeOf(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, base, tree string) (verdict judge.Verdict) {
	port := watch(vcs, root)
	port.base = base
	vcs = port
	defer func() { verdict = port.or(verdict) }()
	if !vcs.Knows(root, base) {
		return judge.Denied("todd-error", "git does not know the base "+base+": pass a branch, tag or commit")
	}
	tmp, err := os.MkdirTemp("", "todd-tree-")
	if err != nil {
		return judge.Denied("todd-error", "todd could not make a temp dir for "+tree+" ("+err.Error()+")")
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	dir, err := vcs.ReadTree(root, tree, tmp)
	if err != nil {
		return judge.Denied("todd-error", "git could not check out "+tree+" ("+err.Error()+")")
	}
	// A tree with no file of the project: its dir is there and empty, as in
	// a checkout. One that todd cannot make, viewOf cannot tell about.
	_ = os.MkdirAll(dir, os.ModePerm)
	view, err := viewOf(vcs, root, base, tree, dir)
	if err != nil {
		return unlisted(err)
	}
	view.prefix, _ = filepath.Rel(tmp, dir) // no error: dir is in tmp
	defer cachedir.Drop(dir)                // the cache is keyed by the root, new each time
	_ = copyIgnored(vcs, l, root, dir)      // a file not copied is missing for the tests
	// The map of HEAD is the project's, not the temp dir's: built once.
	if head, ok := kept.Head(root); ok {
		_ = kept.SaveHead(dir, head)
	}
	v := CheckTree(broker, kept, view, l, runner.WithProject(vcs, c, root), dir, "HEAD")
	// After a failure of git the map can be of a copy without the ignored files.
	if head, ok := kept.Head(dir); ok && port.first.Load() == nil {
		_ = kept.SaveHead(root, head)
	}
	return v
}

// unlisted is the verdict when git failed with err to list the changes
// (#2161).
func unlisted(err error) judge.Verdict {
	return judge.Denied("todd-error", "git could not list the changes since the base ("+err.Error()+"): run the same step again; if it ends here again, fix what git names")
}

// testsSinceBase judges a change to tests only as a test refactor (Q75): each
// changed test file, as an edit to a copy of the base (#562) that holds the
// files judged before it. A deleted test file is judged as its removal
// (runner.Removed, #1222).
func testsSinceBase(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) judge.Verdict {
	tests := cycle.ChangedFiles(vcs, l, root, c.Base, lang.Test)
	names, err := cycle.Rev(c.Base).Listed(vcs, root)
	if err != nil {
		return unlisted(err)
	}
	for _, f := range names {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil && l.Classify(f) == lang.Test {
			tests[f] = runner.Removed
		}
	}
	if len(tests) == 0 {
		return judge.Allow("green")
	}
	base, done, problem := baseCopy(vcs, l, root, c.Base)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	defer done()
	// The map of the base is the one headMap built of it (#562): the
	// latest map of the base's copy, so its tests do not map it again.
	if head, ok := kept.Head(root); ok {
		_ = kept.Save(base, head)
	}
	verdict := judge.Allow("green")
	for _, f := range slices.Sorted(maps.Keys(tests)) {
		foldersAbove(root, base, f)
		if verdict = checkTest(broker, kept, vcs, l, c, base, f, tests[f]); verdict.Verdict != "allow" {
			return verdict
		}
		// ponytail: the copy is ours; a failed write leaves the base's
		// version of f for the next file's check.
		_ = runner.SetFile(base, f, tests[f]) // through no link of the base (#1963)
	}
	return verdict
}

// foldersAbove makes each folder of root above file a folder in base too: a
// link or a file in its place is removed (#1963), never what is behind it.
func foldersAbove(root, base, file string) {
	dir := filepath.Dir(file)
	if dir == "." {
		return
	}
	foldersAbove(root, base, dir)
	now, err := os.Lstat(filepath.Join(root, dir))
	was, errBase := os.Lstat(filepath.Join(base, dir))
	if err == nil && errBase == nil && now.IsDir() && !was.IsDir() {
		_ = os.Remove(filepath.Join(base, dir)) // one that stays is a problem of the file's check
	}
}

// baseCopy is the base (#562): a temp dir that git writes the files of rev
// into, as a checkout has them (#1963), with the files git ignores in root,
// and with no git worktree. dir is the dir of root in it. done removes it
// and its caches.
func baseCopy(vcs vcs.VCS, l lang.Language, root, rev string) (dir string, done func(), problem string) {
	tmp, err := os.MkdirTemp("", "todd-base-")
	if err != nil {
		return "", nil, "todd could not copy the project (" + err.Error() + ")"
	}
	dir, err = vcs.ReadTree(root, rev, tmp)
	if err != nil {
		_ = os.RemoveAll(tmp)
		return "", nil, "git could not check out " + rev + " (" + err.Error() + ")"
	}
	// A base with no file of the project: its dir is there, as in CheckTreeOf.
	// A link or a file in its place goes first: nothing is written behind it.
	rel, _ := filepath.Rel(tmp, dir) // no error: dir is in tmp
	at := tmp
	for _, name := range strings.Split(rel, string(filepath.Separator)) {
		at = filepath.Join(at, name)
		if fi, err := os.Lstat(at); err == nil && !fi.IsDir() {
			_ = os.Remove(at)
		}
	}
	_ = os.MkdirAll(dir, os.ModePerm)
	listed := toddignore.Listed(vcs, root) // Q78: the base is in no repo, so no later copy of it can tell
	if err := copyIgnoredBut(vcs, l, root, dir, listed); err != nil {
		_ = os.RemoveAll(tmp)
		return "", nil, "todd could not copy the project (" + err.Error() + ")"
	}
	for f := range listed {
		_ = runner.SetFile(dir, f, runner.Removed) // one under a link of the base is not git's file there: it stays
	}
	return dir, func() {
		cachedir.Drop(dir) // the cache is keyed by the root, new each time
		_ = os.RemoveAll(tmp)
	}, ""
}

// headMap gives root a map of HEAD when it has none (#286): a checkpoint's
// dirty tree never builds one, and without it every test runs. It is built
// in a copy of HEAD with no git (#562), as on a clean tree. A problem leaves it out:
// every test runs. ponytail: a map of an older HEAD stays, its stale units
// run; #280 and #136 build one of another tree-ish.
func headMap(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) {
	if _, ok := kept.Head(root); ok {
		return
	}
	// The copy holds the files git ignores (.env, caches), as the tree a
	// checkpoint judges does: without them each would be a change.
	base, done, problem := baseCopy(vcs, l, root, "HEAD")
	if problem != "" {
		return
	}
	defer done()
	c.Checkpoint = nil // it keeps root's toolchain fingerprint; the copy has its own (#1833)
	_, _ = result.HeadMap(kept, vcs, l, c, base)
	if head, ok := kept.Head(base); ok {
		_ = kept.SaveHead(root, head)
	}
}

// copyIgnored is copyIgnoredBut with no file left out: the .toddignore on
// disk says nothing about the tree in dst, which can have its own (#1963).
func copyIgnored(vcs vcs.VCS, l lang.Language, root, dst string) error {
	return copyIgnoredBut(vcs, l, root, dst, nil)
}

// copyIgnoredBut copies the files git ignores in root to dst, all but l's
// vendor folder and those listed, which it does not read. What dst has stays,
// and nothing is written through a link of it (#1963): the copy is made in a
// dir of its own, then moved. The error is the first one: it ends the copy of
// that ignored path, the others are copied all the same. Nothing is copied when
// git cannot list the files.
func copyIgnoredBut(vcs vcs.VCS, l lang.Language, root, dst string, listed map[string]bool) error {
	tmp, first := os.MkdirTemp("", "todd-ignored-")
	if first != nil {
		return first
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	paths, err := vcs.Ignored(root)
	if err != nil {
		return err
	}
	for _, p := range paths {
		if p = strings.TrimSuffix(p, "/"); !slices.Contains(runner.VendorOf(l), p) {
			to := filepath.Join(tmp, p)
			_ = os.MkdirAll(filepath.Dir(to), os.ModePerm) // a failure fails the copy
			if err := runner.CopyPath(root, p, to, listed); first == nil {
				first = err
			}
		}
	}
	if err := moveBeside(tmp, dst); first == nil {
		first = err
	}
	return first
}

// moveBeside moves what the dir from holds into the dir to, but what to has:
// only a dir that both have is entered, and a link is none in either. The
// error is the first one; the rest is moved all the same.
func moveBeside(from, to string) error {
	entries, first := os.ReadDir(from)
	for _, e := range entries {
		src, at := filepath.Join(from, e.Name()), filepath.Join(to, e.Name())
		there, err := os.Lstat(at)
		if err != nil {
			err = os.Rename(src, at)
		} else if there.IsDir() && e.IsDir() {
			err = moveBeside(src, at)
		}
		if first == nil {
			first = err
		}
	}
	return first
}

// baseGreen says the tests as they are pass on the base's production code,
// as a production edit on a green tree (Q75). A problem ends the check: no
// check after it lists this tree (#2201, Q104). ponytail: a new production
// file is emptied, not removed; an empty file that builds reads as absent,
// one that does not is red, as a test of missing code is.
func baseGreen(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) (green bool, problem string) {
	base := map[string]string{}
	for f := range cycle.ChangedFiles(vcs, l, root, c.Base, lang.Production) {
		head, _ := vcs.File(root, c.Base, f) // a new file: none
		base[f] = string(head)
	}
	s, problem := result.State(kept, vcs, l, c, root, base, false)
	return s.Result == lang.Green, problem
}

// checkRed judges a production edit on a red or amber tree
// (#7, #222): allowed, unless it breaks a test that passed (Q67) or it
// turns the tests green while a line it changed has a mutant no test
// detects (or no test runs): then it does more than the tests demand.
func checkRed(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, before judge.State) judge.Verdict {
	green := before.Result == lang.Green
	files := map[string]string{file: content}
	var after judge.State
	var problem string
	var broke judge.Verdict
	skipped := false // the step ended at its dirty run (#606)
	if before.Result == lang.Red {
		// A build the edit fails that stops a test building which passed
		// before (Q67) is denied at the dirty run: no affected run can undo
		// it (#1132).
		after, problem = result.StateUnless(kept, vcs, l, c, root, files, func(s judge.State) bool {
			var o judge.Outcome
			o, before = transitionReran(kept, vcs, l, c, root, lang.Production, before, removalSoFar(kept, vcs, l, c, root, file, content, s))
			broke = o.Verdict
			return broke.Cause == "breaks-build"
		})
	} else if before.Result == lang.Amber {
		// On an amber tree, whatever made it amber, a dirty run that does
		// not build ends the check (#606): a test broken meanwhile is found
		// at the next step that builds.
		after, problem = result.StateUnless(kept, vcs, l, c, root, files, func(judge.State) bool {
			skipped = true
			return true
		})
	} else {
		after, problem = result.State(kept, vcs, l, c, root, files, !green)
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if broke.Cause == "breaks-build" {
		return broke
	}
	if skipped { // the rerun of the tree before waits for the skip base (Q119)
		return sinceSkipBase(kept, vcs, l, c, root, files, after, true, judge.Allowed("amber", after))
	}
	after = removalSoFar(kept, vcs, l, c, root, file, content, after) // a removal goes on (#1003)
	return sinceSkipBase(kept, vcs, l, c, root, files, after, false, judgeAfter(broker, kept, vcs, before, after, l, c, root, file, content, green))
}

// testResult runs the tests in dir (only units unless nil). problem says
// why the tests could not run, or is "".
func testResult(l lang.Language, c runner.Config, dir string, units []lang.Unit) (r lang.Result, cause, problem string) {
	r, cause, _, problem = runner.Tests(l, c, dir, units)
	return r, cause, problem
}
