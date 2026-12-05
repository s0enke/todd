package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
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
// there. A mutant on one of them that the tests after the edit miss can't
// be confirmed against the last green yet (#1028): a todd-error. ponytail:
// no pass two, so a mutant only another package's tests detect is one.
func lastGreen(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	return lastGreenOf(l, l, c, root, file, content)
}

// lastGreenOf is lastGreen with mutator's mutation runs, e.g. of only the
// tests that pass after the edit (#1028): a broken test fails on every
// mutant, so it would seem to detect them all. No mutator: no test passes
// after the edit, so none detects a mutant of the code the deleted tests
// ran.
func lastGreenOf(l, mutator lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	cov, problem := lastGreenMap(l, root, base.Since(root, c.Base))
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	targets, sources := testedit.RanTargets(l, root, cov, file, content)
	if mutator == nil && len(targets) > 0 {
		return judge.Denied("todd-error", "no test passes after this edit to detect the mutants of "+strings.Join(slices.Sorted(maps.Keys(sources)), ", ")+", which the deleted tests ran at the last green (#1028)")
	}
	pkg, tests := testedit.EditedTests(cov, file, root, l, content)
	ran := covcache.RanBy(cov.Units, pkg, tests)
	after := maps.Clone(sources)
	after[file] = content
	missed, problem := mutation.PassOneMapped(targets, l, mutator, c, root, after, func(m lang.Mutant) bool {
		f := filepath.Clean(m.File)
		return ran[f][mutation.AtStatement(l, []byte(sources[f]), m).Line]
	})
	if len(missed) > 0 {
		var at []string
		for _, m := range missed {
			at = append(at, m.File+":"+strconv.Itoa(m.Line)+" "+m.Mutator)
		}
		problem = "the tests after this edit miss " + strings.Join(at, ", ") + ", on code the deleted tests ran at the last green, and todd can't yet confirm against the last green whether they detected it (#1028)"
	}
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	return judge.Allowed("refactor", judge.State{Result: lang.Green})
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
