package check

import (
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

func judgeAfter(before judge.State, after judge.State, l lang.Language, c runner.Config, root string, file string, content string, green bool) judge.Verdict {
	o := judge.Transition(lang.Production, before, after)
	if o.Next == judge.RunBeforeFailed {
		_, results, problem := runner.UnitsResult(l, c, root, nil, judge.RerunBefore(before, after))
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
		before = judge.Reran(before, after, results)
		o = judge.Transition(lang.Production, before, after)
	}
	if o.Next == judge.Final {
		return o.Verdict
	}
	// Every production file changed since the last green (Q86), not only
	// this one: the others may have changed while the tests stayed red (#134).
	since := base.Since(root, c.Base)
	files := cycle.ChangedProductionSince(l, root, since, file, content)
	// Only the packages with changed lines are mutated (Q33, Q61), on those
	// lines only in diff mode (Q76).
	scope, problem := cycle.ScopeSince(l, root, since, file, content)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	// A changed statement no test runs needs no mutant to tell (#260); an
	// embedded file may run as a copy coverage cannot see.
	cov, problem := runner.UnitsMap(l, c, root, files)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	unrun := cycle.Unrun(l, scope, cov, files)
	if len(unrun) > 0 {
		return judge.Unrun(green, unrun)
	}
	// Where the adapter has a diff mode, it mutates only the changed lines,
	// not the functions holding them (#361, ADR 0010).
	dl, mutated := cycle.DiffingSince(l, root, since, files)
	run := mutation.Selecting(dl, func(pkg string, funcs []string) lang.Language {
		return mutation.TestsRunningIn(dl, c, cov, root, pkg, file, content, funcs)
	})
	left, problem := mutation.SurvivorsWith(l, run, c, root, files, mutated, scope.Packages, scope.Changed)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	// The gate judged every production change since the last green: its
	// allow moves the record there.
	if green {
		return base.Judged(l, root, file, content, judge.Refactor(left))
	}
	return base.Judged(l, root, file, content, judge.OverImplemented(left))
}
