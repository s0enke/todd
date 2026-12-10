package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
)

// lastGreen judges the test edit of file to content that ends a removal on
// a tree that doesn't build (#1026) against the last green, as spec #999
// says, not against the tree before the edit: the last green's map, moved
// through the removal, names the remaining lines the edited tests ran
// there. A mutant on one of them that the tests after the edit miss, in
// its package and then in all (pass two), is lost if the tests that ran
// it at the last green detect it there (#1028).
func lastGreen(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	return lastGreenOf(l, l, c, root, file, content)
}

// lastGreenOf is lastGreen with mutator's mutation runs, e.g. of only the
// tests that pass after the edit (#1028): a broken test fails on every
// mutant, so it would seem to detect them all. No mutator: no test passes
// after the edit, so none detects a mutant of the code the deleted tests
// ran.
func lastGreenOf(l, mutator lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	return lastGreenBy(l, c, root, file, content, func(lang.CoverageMap) lang.Language { return mutator })
}

// lastGreenBy is lastGreenOf with the mutator mutatorOf gives for the last
// green's map, which knows each package's dir (#1207).
func lastGreenBy(l lang.Language, c runner.Config, root, file, content string, mutatorOf func(lang.CoverageMap) lang.Language) judge.Verdict {
	since := base.For(l, root, c)
	cov, problem := lastGreenMap(l, root, since)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	mutator := mutatorOf(cov)
	// The edit's tests are those changed since the last green, also in steps
	// todd did not judge (amber), not only since the file on disk (#1186). A
	// file not there: nothing in it was green, so its steps, judged one by
	// one, leave the one on disk to compare.
	old, err := since.File(root, file)
	if err != nil {
		old, _ = os.ReadFile(filepath.Join(root, file))
	}
	was := func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
		return atLastGreenKeeping(l, c, root, sources, missed, keep)
	}
	return otherTestsSinceFor(l, mutator, c, root, file, content, since, cov, was, lostSinceFor(l, mutator, c, root, file, old, content, cov, was))
}

// otherTestsSince is v, the verdict on the edit of file to content, unless
// it allows and a test file other than file changed since the last green,
// judged as an edit from it to disk on the tree with the edit, is denied:
// amber steps were not judged (#1192).
func otherTestsSince(l, mutator lang.Language, c runner.Config, root, file, content string, since cycle.Base, cov lang.CoverageMap, was func(sources map[string]string, missed []lang.Mutant) (map[lang.Mutant]bool, string), v judge.Verdict) judge.Verdict {
	return otherTestsSinceFor(l, mutator, c, root, file, content, since, cov, keepless(was), v)
}

// keepless is was, which runs every unit at the last green, with keep
// ignored (Q125, #1267).
func keepless(was func(sources map[string]string, missed []lang.Mutant) (map[lang.Mutant]bool, string)) func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
	return func(sources map[string]string, missed []lang.Mutant, _ func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
		return was(sources, missed)
	}
}

// otherTestsSinceFor is otherTestsSince with a was that runs only the units
// keep keeps at the last green (Q125, #1267).
func otherTestsSinceFor(l, mutator lang.Language, c runner.Config, root, file, content string, since cycle.Base, cov lang.CoverageMap, was func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string), v judge.Verdict) judge.Verdict {
	if v.Verdict != "allow" {
		return v
	}
	for _, f := range since.Changed(root) {
		if f == filepath.ToSlash(file) || l.Classify(f) != lang.Test {
			continue
		}
		old, err := since.File(root, f)
		if err != nil { // new since: nothing in it was green; a test moved into it is judged through the file it left
			continue
		}
		now, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		pkg, tests := testedit.EditedTestsFrom(cov, f, root, l, old, string(now))
		if _, unread := testedit.Changes(l, old, now); os.IsNotExist(err) && unread != nil { // deleted, an edit the language can't read: exactly its tests, not all of pkg's (gap #1196)
			named, _ := l.Tests(old)
			tests = append([]string{}, slices.Collect(maps.Keys(named))...)
		}
		if w := lostSinceOf(l, mutator, c, root, map[string]string{file: content}, pkg, tests, cov, was); w.Verdict != "allow" {
			return w
		}
	}
	return v
}

// lostSince judges the edit of file from old to content by cov, a map of
// the last green: a mutant of a line the edited tests ran there that the
// tests after it miss, in its package and then in all (pass two), is lost
// if was says the tests that ran it at the last green detect it there.
func lostSince(l, mutator lang.Language, c runner.Config, root, file string, old []byte, content string, cov lang.CoverageMap, was func(sources map[string]string, missed []lang.Mutant) (map[lang.Mutant]bool, string)) judge.Verdict {
	return lostSinceFor(l, mutator, c, root, file, old, content, cov, keepless(was))
}

// lostSinceFor is lostSince with a was that runs only the units keep keeps
// at the last green (Q125, #1267).
func lostSinceFor(l, mutator lang.Language, c runner.Config, root, file string, old []byte, content string, cov lang.CoverageMap, was func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string)) judge.Verdict {
	pkg, tests := testedit.EditedTestsFrom(cov, file, root, l, old, content)
	return lostSinceOf(l, mutator, c, root, map[string]string{file: content}, pkg, tests, cov, was)
}

// lostSinceOf is lostSince of the tests of pkg (nil: all of pkg's; empty:
// none, #1158), on the tree with edited set. was runs only the units of
// those tests at the last green, which keep keeps (Q125, #1267).
func lostSinceOf(l, mutator lang.Language, c runner.Config, root string, edited map[string]string, pkg string, tests []string, cov lang.CoverageMap, was func(sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string)) judge.Verdict {
	targets, sources := testedit.RanTargetsOf(l, root, cov, pkg, tests)
	if mutator == nil && len(targets) > 0 {
		return judge.Denied("todd-error", "no test passes after this edit to detect the mutants of "+strings.Join(slices.Sorted(maps.Keys(sources)), ", ")+", which the deleted tests ran at the last green (#1028)")
	}
	ran := covcache.RanBy(cov.Units, pkg, tests)
	after := maps.Clone(sources)
	maps.Copy(after, edited)
	missed, problem := mutation.PassOneMapped(targets, l, mutator, c, root, after, func(m lang.Mutant) bool {
		f := filepath.Clean(m.File)
		return ran[f][mutation.AtStatement(l, []byte(sources[f]), m).Line]
	})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	return lostOf(missed, func(missed []lang.Mutant) (map[lang.Mutant]bool, string) {
		return was(sources, missed, editedBy(pkg, tests))
	}, func(missed []lang.Mutant) ([]lang.Mutant, string) {
		return passTwo(l, c, root, after, missed)
	})
}

// passTwo keeps the mutants of missed that no test passing on the tree
// after the edit (after set) detects either (#1028), as mutation.PassTwo
// does but for the failing ones: a broken test fails on every mutant.
func passTwo(l lang.Language, c runner.Config, root string, after map[string]string, missed []lang.Mutant) ([]lang.Mutant, string) {
	now, _ := runner.UnitsMap(l, c, root, after) // none: no unit, so all are left for the last green
	var passing []lang.Unit
	for _, u := range now.Units {
		if !u.Failed {
			passing = append(passing, u)
		}
	}
	now.Units = passing
	left, _, problem := mutation.DetectedIn(l, c, root, after, missed, now)
	return left, problem
}

// atLastGreenKeeping says for each mutant of missed, of sources as they are
// after a removal, whether the tests that ran its line at the last green,
// of the units keep keeps (Q125, #1267), detect it there (#1028): moved
// back by its changed lines, it runs in the last green's own copy of the
// tree, built only when one is missed, with no file new since (#1033),
// through pass one by the last green map's packages (#1148), and a kill
// counts once a run alone repeats it (Q89).
func atLastGreenKeeping(l lang.Language, c runner.Config, root string, sources map[string]string, missed []lang.Mutant, keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
	k := l.(lang.Keeper) // lastGreenMap had it
	return atLastGreenOf(l, c, root, sources, missed, func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool) {
		kept, _ := k.Kept(old, now) // lastGreenMap moved the map through it
		return mutation.MovedBack(mu, string(old), kept)
	}, keep)
}

// atLastGreenBy is atLastGreen with move, which moves a mutant of a file now
// back to the file at the last green (old).
func atLastGreenBy(l lang.Language, c runner.Config, root string, sources map[string]string, missed []lang.Mutant, move func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool)) (map[lang.Mutant]bool, string) {
	return atLastGreenOf(l, c, root, sources, missed, move, func(lang.Unit) bool { return true })
}

// atLastGreenOf is atLastGreenBy with only the last green's units keep keeps,
// e.g. the edited tests' (Q125, #1267).
func atLastGreenOf(l lang.Language, c runner.Config, root string, sources map[string]string, missed []lang.Mutant, move func(mu lang.Mutant, old, now []byte) (lang.Mutant, bool), keep func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
	since := base.For(l, root, c)
	m, _ := base.Map(root) // lastGreenMap had it
	m.Map.Units = slices.DeleteFunc(slices.Clone(m.Map.Units), func(u lang.Unit) bool { return !keep(u) })
	units := map[lang.Mutant][]lang.Unit{}
	var moved, from []lang.Mutant
	for _, mu := range missed {
		f := filepath.Clean(mu.File)
		old, _ := since.File(root, f)
		back, ok := move(mu, old, []byte(sources[f]))
		if !ok {
			return nil, "todd could not move the mutant " + mu.File + ":" + strconv.Itoa(mu.Line) + " " + mu.Mutator + " back to the last green, to confirm it there (#1028)"
		}
		units[back] = covcache.Covering(m.Map.Units, mutation.AtStatement(l, old, back))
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
		tree, problem = base.Tree(root, since)
		defer func() { _ = os.RemoveAll(tree) }()
		of := func(m lang.Mutant) []lang.Unit { return units[m] }
		if problem == "" {
			caught, problem = mutation.Caught(l, c, m.Map.Packages, tree, nil, moved, of)
		}
		if problem == "" {
			// A kill counts only once a run alone repeats it (#549, Q89).
			var kills, confirmed []lang.Mutant
			for i, ok := range caught {
				if ok {
					kills = append(kills, moved[i])
				}
			}
			confirmed, problem = mutation.ConfirmLost(l, c, tree, nil, kills, of)
			for i := range caught {
				caught[i] = slices.Contains(confirmed, moved[i])
			}
		}
	}
	was := map[lang.Mutant]bool{}
	for i, ok := range caught { // none on a problem, which the caller denies
		was[from[i]] = ok
	}
	return was, problem
}

// lastGreenMap is the last green's map moved to the tree as it is (#1026),
// through each production file changed since, which must only delete.
func lastGreenMap(l lang.Language, root string, since cycle.Base) (lang.CoverageMap, string) {
	m, ok := base.Map(root)
	k, keeper := l.(lang.Keeper)
	if !ok || !keeper {
		return lang.CoverageMap{}, "todd has no map of the last green that it can move through this removal"
	}
	cov := m.Map
	// Before the first last green the map is HEAD's and since is T0 (#560):
	// each file the map ran must be the version since has.
	ran := map[string]bool{}
	for _, u := range m.Map.Units {
		for _, b := range u.Ran {
			ran[b.File] = true
		}
	}
	for _, f := range slices.Sorted(maps.Keys(ran)) {
		was, err := since.File(root, f)
		sum := sha256.Sum256(was)
		if err == nil && m.Tree.Files[filepath.ToSlash(f)] != hex.EncodeToString(sum[:]) {
			return lang.CoverageMap{}, "the last green's map is of another version of " + f
		}
	}
	for f, now := range cycle.ChangedSince(l, root, since, lang.Production) {
		was, _ := since.File(root, f) // a new file: none, of no hash the map has
		sum := sha256.Sum256(was)
		if m.Tree.Files[filepath.ToSlash(f)] != hex.EncodeToString(sum[:]) {
			return lang.CoverageMap{}, "the last green's map is of another version of " + f
		}
		kept, ok := k.Kept(was, []byte(now))
		if !ok {
			return lang.CoverageMap{}, f + " has changed by more than deletions since the last green"
		}
		cov = covcache.Kept(cov, filepath.ToSlash(f), kept)
	}
	return cov, ""
}
