// Package start is todd's own run of a tree that it has not seen (#1694): the
// rule that asks for one, the seen tree the rule reads, and the run.
package start

import (
	"maps"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// seenFile is the seen tree of a project root, beside its record: the hash
// of each code file (path -> hash).
const seenFile = "seen-tree.json"

// Before is asked before a judgement: if the code on disk is neither the seen
// tree nor the tree of the record, or no record loads, it starts. A start is
// one coverage run, of the units the nearest kept map leaves stale and those
// that failed in it (#2095), also if that is none: the run tells whether the
// tree builds (#2065). If it gives no map and no cause, all tests run plainly
// and give the result (#2097). The
// record and the seen tree are then of the tree on disk, whatever the result,
// which is s, and the map beside the record is that of this run, if it gave
// one (#1700). The tree on disk is what the check read at its start (c.Read;
// nil: what Before reads): if a file changed since, or the check's deadline is
// past, nothing is saved, and the next check starts again (Q157).
// Without a start s is the zero State. A tree without an answer for its
// bindings (#2231), a coverage run of no unit that timed out, or a plain run
// that saw no test, as when it did not take place or was stopped, is a problem
// and no start: nothing is written.
func Before(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) (s judge.State, started bool, problem string) {
	begin := time.Now()
	if c.Read == nil {
		c.Read = base.DiskFiles(vcs, l, root)
	}
	now := codeOf(l, c.Read)
	cause := "no record"
	if r, ok := base.Load(root); ok {
		seen, saw := cachedir.Read[map[string]string](root, seenFile)
		hidden := sync.OnceValue(func() map[string]bool { return toddignore.Listed(vcs, root) })
		// An edit of a file that the listing leaves out is in the seen tree
		// (After): it is no change while the file on disk is as todd saw it. A
		// file that .toddignore hides now is one: todd runs other tests.
		maps.DeleteFunc(seen, func(f, hash string) bool {
			if now[f] != "" {
				return false
			}
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
			return err == nil && covermap.FileHash(b) == hash && !hidden()[f]
		})
		if saw && maps.Equal(now, seen) || maps.Equal(now, onlyCode(l, r.Files)) {
			return judge.State{}, false, ""
		}
		cause = "unseen tree"
	}
	a := runwire.WiredBroker{Kept: kept}.For(vcs, l, c).Map(testrun.MapQ{Root: root, Unseen: true})
	s, ran := stateOf(a), len(a.Ran)
	if a.Problem != "" && a.Cause == "" {
		if a.TimedOut || a.Unbound {
			return judge.State{}, false, a.Problem
		}
		p := runner.UnitsRun(vcs, l, c, testrun.UnitsQ{Root: root})
		if len(p.Results) == 0 || p.Cause == "zero-tests" {
			return judge.State{}, false, a.Problem
		}
		s, ran = judge.State{Result: p.Result, Cause: p.Cause, Units: p.Results}, len(p.Results)
	}
	var own *covermap.Taken // nil: the run gave no map
	if a.Problem == "" {
		own = &covermap.Taken{Tree: a.Tree, Map: a.Map}
		keptMap, _ := kept.Of(root, a.Tree)
		own.Edges, own.Orders = keptMap.Edges, keptMap.Orders // the run kept them with its map (#2233)
	}
	saved := base.SaveStart(kept, vcs, l, c, root, c.Read, own)
	if saved { // else an older record may be there: the next check starts again
		_ = cachedir.Write(root, seenFile, now) // not saved: the record is of this tree too
	}
	c.Emit(domainevent.StartRan{Result: s.Result.String(), Cause: cause, Units: ran, Saved: saved, Took: time.Since(begin)})
	return s, true, ""
}

// After is told the final verdict of a check with c on an edit that sets
// file to content: the seen tree is then the code that the check read at its
// start (c.Read, not nil), with the edit if it was allowed. If a file changed
// since, or the check's deadline is past, the seen tree stays (Q157).
func After(vcs vcs.VCS, l base.Classifier, c runner.Config, root, file, content string, allowed bool) {
	if !base.Same(vcs, l, c, root) {
		return
	}
	files := maps.Clone(c.Read)
	if allowed {
		files[filepath.ToSlash(filepath.Clean(file))] = content
	}
	_ = cachedir.Write(root, seenFile, codeOf(l, files)) // not saved: the next check may start once more
}

// stateOf is the result of a start's run: that of every unit of the tree's
// map, also of those that did not run now. A unit that panicked or timed out
// makes it amber, also beside a red test (#2096).
func stateOf(a testrun.MapA) judge.State {
	s := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{}}
	broke := map[string]bool{}
	for _, u := range a.Map.Units {
		s.Units[lang.UnitID{u.Package, u.Test}] = !u.Failed
		broke[u.Broke] = true
	}
	switch {
	case a.Cause != "":
		s.Result, s.Cause = lang.Amber, a.Cause
	case len(s.Units) == 0:
		s.Result, s.Cause = lang.Amber, "zero-tests"
	case broke["panic"]:
		s.Result, s.Cause = lang.Amber, "panic"
	case broke["timeout"]:
		s.Result, s.Cause = lang.Amber, "timeout"
	case broke["package-failed"]:
		s.Cause = "package-failed"
	case covermap.Green(a.Map):
		s.Result = lang.Green
	}
	return s
}

// codeOf is the code of files (path -> content), as path -> hash.
func codeOf(l base.Classifier, files map[string]string) map[string]string {
	r, _ := base.Next(l, base.Record{}, files, base.Step{})
	return onlyCode(l, r.Files)
}

// onlyCode is hashes (path -> hash) without the files of kind Other.
func onlyCode(l base.Classifier, hashes map[string]string) map[string]string {
	code := maps.Clone(hashes)
	maps.DeleteFunc(code, func(f, _ string) bool { return l.Classify(f) == lang.Other })
	return code
}
