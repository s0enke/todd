package refactor

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// lastGreenRun is how a last green judgment runs pass one: none says
// whether no unit passes after the edit, so no run runs a test (#1028).
// Its runs are selectionRun and, around it, passingRun.
type lastGreenRun interface {
	none(targets map[string]cycle.Target) bool
	passOne(targets map[string]cycle.Target, l lang.Language, c runner.Config, root string, after map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string)
}

// lastGreenRunBy judges the test edit of file to content that ends a
// removal on a tree that doesn't build (#1026) against the last green, as
// spec #999 says, not against the tree before the edit: the last green's
// map, moved through the removal, names the remaining lines the edited
// tests ran there. A mutant on one of them that the tests after the edit
// miss, in its package and then in all (pass two), is lost if the tests
// that ran it at the last green detect it there (#1028). Its mutation runs
// are those of the run runOf gives for the last green's map, which knows
// each package's dir (#1207, #1362), e.g. of only the tests that pass
// after the edit: a broken test fails on every mutant, so it would seem to
// detect them all. A run where no unit passes: none detects a mutant of
// the code the deleted tests ran. With mutants off (#2261) nothing is judged.
func lastGreenRunBy(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, runOf func(lang.CoverageMap) lastGreenRun) judge.Verdict {
	if c.MutantsOff {
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	c.Route = "against-last-green"
	since := base.For(vcs, l, root, c)
	// The map is brought in step with its record first, then moved (#1197).
	m, problem := base.MapInStep(kept, vcs, l, c, root, since)
	var cov lang.CoverageMap
	if problem == "" {
		cov, problem = m.Moved(vcs)
	}
	if problem != "" {
		return judge.Denied("todd-error", problem+mapWayOut(vcs, l, root, file, since))
	}
	mutator := runOf(cov)
	// The edit's tests are those changed since the last green, also in steps
	// todd did not judge (amber), not only since the file on disk (#1186). A
	// file not there: nothing in it was green, so its steps, judged one by
	// one, leave the one on disk to compare.
	old, err := since.File(vcs, root, file)
	if err != nil {
		old, _ = os.ReadFile(filepath.Join(root, file))
	}
	was := func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
		return atLastGreen(kept, vcs, l, c, root, sources, missed, keep)
	}
	confirm := func(sources map[string]string, lost []lang.Mutant, keep func(lang.Unit) bool) ([]lang.Mutant, string) {
		return confirmedAtLastGreen(kept, vcs, l, c, root, sources, lost, keep)
	}
	pkg, tests := testedit.EditedTestsSince(cov, file, l, old, content, testFilesAt(vcs, l, root, since))
	v := lostSinceOf(broker, vcs, l, mutator, c, root, map[string]string{file: content}, pkg, tests, cov, was, confirm)
	return otherTestsSince(broker, vcs, l, mutator, c, root, file, content, since, cov, was, v, confirm)
}

// otherTestsSince is v, the verdict on the edit of file to content,
// unless it allows and a test file other than file changed since the last
// green, judged as an edit from it to disk on the tree with the edit, is
// denied: amber steps were not judged (#1192).
func otherTestsSince(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, mutator lastGreenRun, c runner.Config, root, file, content string, since cycle.Base, cov lang.CoverageMap, was func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string), v judge.Verdict, confirm func(sources map[string]string, lost []lang.Mutant, keep func(lang.Unit) bool) ([]lang.Mutant, string)) judge.Verdict {
	if v.Verdict != "allow" {
		return v
	}
	for _, e := range otherEditsSince(vcs, l, root, file, since, cov) {
		if w := lostSinceOf(broker, vcs, l, mutator, c, root, map[string]string{file: content}, e.pkg, e.tests, cov, was, confirm); w.Verdict != "allow" {
			return w
		}
	}
	return v
}

// editedTests are the tests of package pkg that the change of one test file
// touches (nil: all of pkg's; empty: none, #1158).
type editedTests struct {
	pkg   string
	tests []string
}

// editsSince are the edited tests of the edit of file from old, its content
// at the last green, to content if file is a test file, then those of the
// other test files changed since (otherEditsSince).
func editsSince(vcs vcs.VCS, l lang.Language, root, file string, old []byte, content string, since cycle.Base, cov lang.CoverageMap) []editedTests {
	var edits []editedTests
	if l.Classify(file) == lang.Test {
		pkg, tests := testedit.EditedTestsSince(cov, file, l, old, content, testFilesAt(vcs, l, root, since))
		edits = append(edits, editedTests{pkg: pkg, tests: tests})
	}
	return append(edits, otherEditsSince(vcs, l, root, file, since, cov)...)
}

// testFilesAt gives the test files of a dir below root as they were at since
// (path -> source), of which the last green's map has the lines (#1864); an
// error if since holds no content of one.
func testFilesAt(vcs vcs.VCS, l lang.Language, root string, since cycle.Base) func(dir string) (map[string][]byte, error) {
	return func(dir string) (map[string][]byte, error) {
		files, _ := testedit.FilesOnDisk(l, root)(dir) // gives no error
		for _, f := range since.ChangedBy(vcs, root) {
			name := filepath.FromSlash(f)
			if filepath.Dir(name) != dir || l.Classify(name) != lang.Test {
				continue
			}
			src, err := since.File(vcs, root, f)
			if errors.Is(err, base.ErrNoContent) {
				return nil, err
			}
			files[name] = src
			if err != nil { // new since
				delete(files, name)
			}
		}
		return files, nil
	}
}

// otherEditsSince are the edited tests of each test file other than file
// changed since the last green, from it to disk, in the files' order.
func otherEditsSince(vcs vcs.VCS, l lang.Language, root, file string, since cycle.Base, cov lang.CoverageMap) []editedTests {
	var edits []editedTests
	for _, f := range since.ChangedBy(vcs, root) {
		if f == filepath.ToSlash(file) || l.Classify(f) != lang.Test {
			continue
		}
		old, err := since.File(vcs, root, f)
		if errors.Is(err, base.ErrNoContent) { // not judged (#1894); one new since is an edit from an empty file (#1417)
			continue
		}
		now, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		pkg, tests := testedit.EditedTestsSince(cov, f, l, old, string(now), testFilesAt(vcs, l, root, since))
		if err != nil && !os.IsNotExist(err) { // there, but unreadable: all of pkg's tests; a deleted file is an empty version
			tests = nil
		}
		edits = append(edits, editedTests{pkg: pkg, tests: tests})
	}
	return edits
}

// lostSinceOf judges the edited tests of pkg (nil: all of pkg's; empty:
// none, #1158) by cov, a map of the last green, on the tree with edited set:
// a mutant of a line they ran there that the tests after it miss, in its
// package and then in all (pass two), is lost if was says they detect it
// there. was runs only their units at the last green, which keep keeps
// (Q125, #1267).
func lostSinceOf(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, mutator lastGreenRun, c runner.Config, root string, edited map[string]string, pkg string, tests []string, cov lang.CoverageMap, was func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string), confirm func(sources map[string]string, lost []lang.Mutant, keep func(lang.Unit) bool) ([]lang.Mutant, string)) judge.Verdict {
	targets, sources := testedit.RanTargetsIn(l, root, cov, pkg, tests, edited) // cov is of the tree with edited set
	if mutator.none(targets) && len(targets) > 0 {
		return judge.Denied("todd-error", "no test passes after this edit to detect the mutants of "+strings.Join(slices.Sorted(maps.Keys(sources)), ", ")+", which the deleted tests ran at the last green (#1028)")
	}
	ran := covermap.RanBy(cov.Units, pkg, tests)
	after := maps.Clone(sources)
	maps.Copy(after, edited)
	missed, problem := mutator.passOne(targets, l, c, root, after, func(m lang.Mutant) bool {
		f := filepath.Clean(m.File)
		return ran[f][mutation.AtStatement(l, []byte(sources[f]), m).Line]
	})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	return lostOf(missed, func(missed []lang.Mutant) (map[lang.Mutant]bool, string) {
		at, problem := was(sources, missed, editedBy(pkg, tests))
		held := 0
		for _, m := range missed {
			if at[m] {
				held++
			}
		}
		c.Emit(domainevent.LostSinceHeld{Missed: len(missed), Held: held}) // the ones pass two runs on (#1277)
		return at, problem
	}, func(missed []lang.Mutant) ([]lang.Mutant, string) {
		return passTwo(broker, vcs, l, c, root, after, missed)
	}, func(lost []lang.Mutant) ([]lang.Mutant, string) {
		return confirm(sources, lost, editedBy(pkg, tests))
	})
}

// passTwo keeps the mutants of missed that no test passing on the tree
// after the edit (after set) detects either (#1028), as mutation.PassTwo
// does but for the failing ones: a broken test fails on every mutant.
func passTwo(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root string, after map[string]string, missed []lang.Mutant) ([]lang.Mutant, string) {
	maps := broker.For(vcs, l, c)
	now := passingNow(maps, root, after)
	left, _, problem := mutation.DetectedIn(vcs, l, c, root, after, missed, now)
	return left, problem
}

// passingNow is the coverage map of the tree after the edit (after set) with
// only the units that pass there.
func passingNow(maps testrun.Maps, root string, after map[string]string) lang.CoverageMap {
	now, _ := testrun.UnitsMap(maps, root, after) // none: no unit, so all are left for the last green
	var passing []lang.Unit
	for _, u := range now.Units {
		if !u.Failed {
			passing = append(passing, u)
		}
	}
	now.Units = passing
	return now
}

// atLastGreen says for each mutant of missed, of sources as they are
// after a removal, whether the tests that ran its line at the last green,
// of the units keep keeps (Q125, #1267), detect it there (#1028): moved
// back by its changed lines, it runs in the last green's own copy of the
// tree, built only when one is missed, with no file new since (#1033),
// through pass one by the last green map's packages (#1148). A kill there
// counts only once a run alone repeats it (Q89), which
// confirmedAtLastGreen runs on what pass two leaves (#1504).
func atLastGreen(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
	return atLastGreenOf(kept, vcs, l, c, root, sources, missed, keptBack(l), keep)
}

// confirmedAtLastGreen is the first mutant of lost, as atLastGreen moves
// it back, whose kill at the last green a run alone repeats (Q89), or none:
// one standing loss denies, so the rest never run (#549, #1504).
func confirmedAtLastGreen(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, sources map[string]string, lost []lang.Mutant, keep func(lang.Unit) bool) ([]lang.Mutant, string) {
	return confirmedAtLastGreenOf(kept, vcs, l, c, root, sources, lost, keptBack(l), keep)
}

// keptBack moves a mutant of a file now back to the file at the last green
// (old) through the lines l's Keeper keeps.
func keptBack(l lang.Language) func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool) {
	k := l.(lang.Keeper) // GreenMap.Moved had it
	return func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool) {
		kept, _ := k.Kept(old, now) // GreenMap.Moved moved the map through it
		return mutation.Back(mu, old, now, kept)
	}
}

// atLastGreenOf is atLastGreen with move, which moves a mutant of a
// file now back to the file at the last green (old).
func atLastGreenOf(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, sources map[string]string, missed []lang.Mutant, move func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool), keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
	first := func(l lang.Language, c runner.Config, tree string, keptFiles []string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string) {
		return passingAtFirstBy(plainRun(vcs), keptFiles, l, c, tree, moved, from, units)
	}
	return atLastGreenBy(kept, vcs, l, c, root, sources, missed, move, keep, first, func(tree string, packages map[string]string, moved []lang.Mutant, of func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return mutation.Caught(vcs, l, c, packages, tree, nil, moved, of)
	})
}

// confirmedAtLastGreenOf is confirmedAtLastGreen with move, as
// atLastGreenOf has it: the last green's tree is copied again for it, as
// it runs only when pass two leaves a mutant. Each unit runs plainly on
// the copy first; one that passed while mapped and fails there is a
// problem that names the files the copy kept as on disk (#1589).
func confirmedAtLastGreenOf(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, sources map[string]string, lost []lang.Mutant, move func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool), keep func(lang.Unit) bool) ([]lang.Mutant, string) {
	every := func(l lang.Language, c runner.Config, tree string, keptFiles []string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string) {
		return passingAtKeptBy(plainRun(vcs), keptFiles, l, c, tree, moved, from, units)
	}
	was, problem := atLastGreenBy(kept, vcs, l, c, root, sources, lost, move, keep, every, func(tree string, _ map[string]string, moved []lang.Mutant, of func(lang.Mutant) []lang.Unit) ([]bool, string) {
		confirmed, problem := mutation.ConfirmLost(vcs, l, c, tree, nil, moved, of)
		out := make([]bool, len(moved))
		for i, m := range moved {
			out[i] = slices.Contains(confirmed, m)
		}
		return out, problem
	})
	var confirmed []lang.Mutant
	for _, m := range lost {
		if was[m] {
			confirmed = append(confirmed, m)
		}
	}
	return confirmed, problem
}

// atLastGreenBy is atLastGreenOf with passing, which leaves out of the
// mutants' units those that fail plainly on the last green's copy tree,
// given the changed files the copy kept as on disk (base.TreeKept), and
// run, which tells for each mutant of moved, of tree, whether its units
// (of) detect it there.
func atLastGreenBy(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, sources map[string]string, missed []lang.Mutant, move func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool), keep func(lang.Unit) bool, passing func(l lang.Language, c runner.Config, tree string, kept []string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string), run func(tree string, packages map[string]string, moved []lang.Mutant, of func(lang.Mutant) []lang.Unit) ([]bool, string)) (map[lang.Mutant]bool, string) {
	since := base.For(vcs, l, root, c)
	m, _ := base.Map(kept, l, c, root) // the caller read it in this check: MapInStep
	m.Map.Units = slices.DeleteFunc(slices.Clone(m.Map.Units), func(u lang.Unit) bool { return !keep(u) })
	units := map[lang.Mutant][]lang.Unit{}
	var moved, from []lang.Mutant
	for _, mu := range missed {
		f := filepath.Clean(mu.File)
		old, _ := since.File(vcs, root, f)
		back, ok := move(mu, old, []byte(sources[f]))
		if !ok {
			return nil, "todd could not move the mutant " + mu.File + ":" + strconv.Itoa(mu.Line) + " " + mu.Mutator + " back to the last green, to confirm it there (#1028)"
		}
		units[back] = covermap.Covering(m.Map.Units, mutation.AtStatement(l, old, back))
		if len(units[back]) == 0 { // no kept unit ran it: not detected; no units would run all (roborev 651)
			continue
		}
		moved = append(moved, back)
		from = append(from, mu)
	}
	var caught []bool
	var problem string
	if len(moved) > 0 {
		var tree string
		var keptFiles []string
		tree, keptFiles, problem = base.TreeKept(vcs, root, since)
		defer func() { _ = os.RemoveAll(tree) }()
		of := func(m lang.Mutant) []lang.Unit { return units[m] }
		if problem == "" {
			moved, from, problem = passing(l, c, tree, keptFiles, moved, from, units)
		}
		if problem == "" {
			caught, problem = run(tree, m.Map.Packages, moved, of)
		}
	}
	was := map[lang.Mutant]bool{}
	for i, ok := range caught { // none on a problem, which the caller denies
		was[from[i]] = ok
	}
	return was, problem
}

// plainRun is the plain run of units in a tree that passingAtFirstBy and
// passingAtKeptBy take: runner.UnitsRunBy with vcs, the port that lists the
// ignored files.
func plainRun(vcs vcs.VCS) func(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	return func(l lang.Language, c runner.Config, tree string, files map[string]string, units []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
		return runner.UnitsRunBy(vcs, l, c, tree, files, units)
	}
}

// passingAtBy leaves out of each mutant's units those that failed while
// mapped and fail plainly in tree, the last green's copy, too, by run, its
// plain run (#1517): a failing test fails on every mutant, so it confirms
// no kill (#1505). One that failed only under coverage and passes plainly
// (#118) stays (roborev 1429). A mutant left with no unit is not detected,
// so it leaves moved and from with its mutant there: no units would run
// all. The plain run runs only when a unit failed while mapped; one that
// ends neither green nor red, as on a timeout, is a problem.
func passingAtBy(run func(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string), l lang.Language, c runner.Config, tree string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string) {
	return passingAtEveryBy(run, false, l, c, tree, moved, from, units)
}

// passingAtFirstBy is the first phase's passingAtBy, with kept, the
// changed files the last green's copy keeps as on disk: with one, the copy
// may not be the last green's, so each unit runs plainly as in the
// confirmation phase (passingAtKeptBy), and a unit that passed while
// mapped and fails there is #1589's problem; its mutants never count as
// held (#1632). With none, no extra run.
func passingAtFirstBy(run func(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string), kept []string, l lang.Language, c runner.Config, tree string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string) {
	if len(kept) > 0 {
		return passingAtKeptBy(run, kept, l, c, tree, moved, from, units)
	}
	return passingAtBy(run, l, c, tree, moved, from, units)
}

// passingAtKeptBy is passingAtEveryBy for the confirmation phase, and for
// the first phase when kept is not empty (passingAtFirstBy, #1632), with
// kept, the changed files the last green's copy keeps as on disk (#1589).
// A unit that passed while mapped and fails plainly on the copy is a
// problem: the copy is not the last green's, and the problem names kept
// as the likely cause and asks to repeat the edit first. One that failed while
// mapped is left out (#1505).
func passingAtKeptBy(run func(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string), kept []string, l lang.Language, c runner.Config, tree string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string) {
	check := func(l lang.Language, c runner.Config, tree string, packages map[string]string, us []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
		r, cause, results, problem := run(l, c, tree, packages, us)
		for _, u := range us {
			if passed, ok := resultOf(results, lang.UnitID{u.Package, u.Test}); r == lang.Red && ok && !passed && !u.Failed { // a timeout keeps #1505's problem
				problem = "todd could not confirm the last green's kills: its test " + u.Test + " fails in its copy with no mutant"
				if len(kept) == 0 {
					return r, cause, results, problem + "; repeat the edit (#1589)"
				}
				return r, cause, results, problem + ". These files changed since the last green and todd could not set them back: " + strings.Join(kept, ", ") + ". Repeat the edit; if it fails again, put these files back to their content at the last green, finish the test edit, then change them again (#1589)"
			}
		}
		return r, cause, results, problem
	}
	return passingAtEveryBy(check, true, l, c, tree, moved, from, units)
}

// passingAtEveryBy is passingAtBy where, with every, each unit runs
// plainly, also one that passed while mapped (#1589): the confirmation
// phase's, and the first phase's when the copy keeps files
// (passingAtFirstBy, #1632), where passingAtKeptBy makes such a unit that
// fails on the copy a problem before the leave-out.
func passingAtEveryBy(run func(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string), every bool, l lang.Language, c runner.Config, tree string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string) {
	var failed []lang.Unit
	seen := map[lang.UnitID]bool{} // once each: its map time counts once (roborev 1438)
	for _, mu := range moved {
		for _, u := range units[mu] {
			if id := (lang.UnitID{u.Package, u.Test}); (every || u.Failed) && !seen[id] {
				seen[id] = true
				failed = append(failed, u)
			}
		}
	}
	if len(failed) == 0 { // nil units would run all
		return moved, from, ""
	}
	r, cause, results, problem := run(l, c, tree, nil, failed) // in a copy: tree stays as it was
	if problem != "" {
		return nil, nil, problem
	}
	if r != lang.Green && r != lang.Red { // a timeout says nothing of its units
		return nil, nil, "todd could not rerun the last green's tests plainly in its copy, to tell which of them fail there: the run ended " + cause + " (#1505)"
	}
	var left, of []lang.Mutant
	for i, mu := range moved {
		units[mu] = slices.DeleteFunc(units[mu], func(u lang.Unit) bool {
			id := lang.UnitID{u.Package, u.Test}
			passed, ok := resultOf(results, id)
			return seen[id] && ok && !passed // one the run did not select takes no failure of its parent (roborev 2203)
		})
		if len(units[mu]) > 0 {
			left, of = append(left, mu), append(of, from[i])
		}
	}
	return left, of, ""
}

// selectionRun runs pass one by s's choice of tests (#1362).
type selectionRun struct {
	s      mutation.Selection
	vcs    vcs.VCS
	broker runner.MapsBroker
}

func (r selectionRun) none(map[string]cycle.Target) bool {
	return r.s.PassesNone()
}

func (r selectionRun) passOne(targets map[string]cycle.Target, l lang.Language, c runner.Config, root string, after map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	return mutation.PassOneMappedBy(r.broker, r.vcs, targets, l, r.s, c, root, after, keep)
}

// passingRun is the selectionRun of sel's selection. Without a target it does
// not ask sel, which may need a coverage run (#2128).
type passingRun struct {
	sel    func() mutation.Selection
	vcs    vcs.VCS
	broker runner.MapsBroker
}

func (r passingRun) none(targets map[string]cycle.Target) bool {
	return len(targets) > 0 && selectionRun{r.sel(), r.vcs, r.broker}.none(targets)
}

func (r passingRun) passOne(targets map[string]cycle.Target, l lang.Language, c runner.Config, root string, after map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	if len(targets) == 0 {
		return nil, ""
	}
	return selectionRun{r.sel(), r.vcs, r.broker}.passOne(targets, l, c, root, after, keep)
}

// LastGreenMap is the last green's map for a check with c (base.Map),
// moved to the tree as it is (#1026), through each production file changed
// since, which must only delete, or why it can't (base.GreenMap.Moved,
// #1331).
func LastGreenMap(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, since cycle.Base) (lang.CoverageMap, string) {
	return base.MapAgainst(kept, l, c, root, since).Moved(vcs)
}
