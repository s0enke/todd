// Package logfile is the log adapter: it gives each domain event its line in
// the log (#1874), Files writes the lines (#1886), and Lines keeps them for
// the message of a hook (#1887). Until the cut (#1888) nothing in production
// uses Files: the runner takes the line from EventLine and writes it.
package logfile

import (
	"fmt"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/savedby"
)

// EventLine is the line of e: the name and the key/value pairs. An event
// type with no line is a programming error, so it panics.
func EventLine(e domainevent.Event) (string, []any) {
	switch e := e.(type) {
	case domainevent.ToolRan:
		return "tool run", []any{"argv", e.Argv, "ms", e.Took.Milliseconds(), "exit", e.Exit, "timed_out", e.TimedOut}
	case domainevent.ToolStderrKept:
		return "tool stderr", []any{"argv", e.Argv, "stderr", e.Stderr}
	case domainevent.TestFailed:
		return "failing test", []any{"package", e.Package, "test", e.Test, "output", e.Output, "truncated", e.Truncated}
	case domainevent.PackageTimed:
		return "package time", []any{"package", e.Package, "expected_ms", e.ExpectedMs, "actual_ms", e.Actual.Milliseconds(), "result", e.Result, "limit", e.Limit.String()}
	case domainevent.StoredRunTaken:
		return "stored run", append([]any{"argv", e.Argv}, savedby.Counted(e.Clone)...)
	case domainevent.StoreHits:
		return "store hit", append([]any{"store", e.Store, "hits", len(e.Hits), "runs", e.Runs}, savedby.Counted(e.Hits...)...)
	case domainevent.StoreHitOfRun:
		return "store hit", append([]any{"store", e.Store, "argv", e.Argv}, savedby.Counted(e.Clone)...)
	case domainevent.StoreHitOfPackage:
		return "store hit", append([]any{"store", e.Store, "package", e.Package}, savedby.Counted(e.Clone)...)
	case domainevent.StoreMissOfTests:
		return "store miss", []any{"store", e.Store, "runs", e.Runs}
	case domainevent.StoreMissOfRun:
		return "store miss", []any{"store", e.Store, "argv", e.Argv}
	case domainevent.StoreMissOfPackage:
		return "store miss", []any{"store", e.Store, "package", e.Package}
	case domainevent.StoreHitOfMutant:
		return "store hit", append([]any{"store", e.Store, "file", e.File, "mutant", e.Mutant}, savedby.Counted(e.Clone)...)
	case domainevent.StoreMissOfMutant:
		return "store miss", []any{"store", e.Store, "file", e.File, "mutant", e.Mutant}
	case domainevent.DetectionMapHit:
		return "store hit", append([]any{"store", "map pass one", "key", e.Key, "argv", e.Argv}, savedby.Counted(e.Clone)...)
	case domainevent.DetectionMapAsked:
		return "detection map", []any{"package", e.Package, "kept", e.Kept, "again", e.Again, "newOnly", e.NewOnly, "unnamed", e.Unnamed}
	case domainevent.LostConfirmed:
		return "lost confirm", []any{"candidates", e.Candidates, "tried", e.Tried, "confirmed", e.Confirmed, "ms", e.Took.Milliseconds()}
	case domainevent.TestsSelected:
		return "selection", []any{"package", e.Package, "whole", e.Whole}
	case domainevent.PassOneRunPlanned:
		return "pass 1 run", passOneRunFields(e)
	case domainevent.PassOneProgressed:
		return "pass 1 progress", progressFields(e)
	case domainevent.PassOneCaught:
		return "pass 1 caught", []any{"package", e.Package, "mutants", e.Mutants, "killed", e.Killed, "survived", e.Survived, "removed", e.Removed, "fallback", e.Fallback, "problem", e.Problem}
	case domainevent.PassOneStatsRead:
		return "pass 1 stats", []any{"package", e.Package, "ms", e.Ms, "reruns", e.Reruns, "ownBuilds", e.OwnBuilds, "wholeFallback", e.WholeFallback, "typeCheckRemoved", e.TypeCheckRemoved, "typeCheckMs", e.TypeCheckMs, "typeCheckProblem", e.TypeCheckProblem, "vetViews", e.VetViews, "vetMs", e.VetMs, "vetFindings", e.VetFindings, "cpuLimited", e.CPULimited}
	case domainevent.PassOneFellBackWhole:
		return "pass 1 whole fallback", []any{"package", e.Package, "output", e.Output}
	case domainevent.StreamLinesSkipped:
		return "pass 1 skipped lines", []any{"package", e.Package, "lines", e.Lines}
	case domainevent.MutantRemovedByTypeCheck:
		return "pass 1 type-check removed", []any{"package", e.Package, "file", e.File, "line", e.Line, "mutator", e.Mutator, "id", e.ID}
	case domainevent.MutantBuiltAlone:
		return "pass 1 own build", []any{"package", e.Package, "file", e.File, "line", e.Line, "mutator", e.Mutator, "id", e.ID, "kind", e.Kind}
	case domainevent.MutantRerunAlone:
		return "pass 1 rerun", []any{"file", e.File, "line", e.Line, "mutator", e.Mutator, "id", e.ID, "detected", e.Detected, "timed out", e.TimedOut}
	case domainevent.MutantMetPassOne:
		return "pass 1 mutant", []any{"file", e.File, "line", e.Line, "mutator", e.Mutator, "id", e.ID, "outcome", e.Outcome}
	case domainevent.MutantRanInTiers:
		return "pass 2 tiers", []any{"file", e.File, "line", e.Line, "id", e.ID, "fast", e.Fast, "slow", e.Slow, "slow ran", e.SlowRan}
	case domainevent.MutantNeededPassTwo:
		return "pass 2 mutant", []any{"file", e.File, "line", e.Line, "mutator", e.Mutator, "id", e.ID, "units", e.Units, "survived", e.Survived, "package", e.Package, "test", e.Test, "ms", e.Took.Milliseconds()}
	case domainevent.DetectionMapKeyNotUsed:
		return e.Key + " key not used", []any{"package", e.Package, "function", e.Function, "mutant", e.Mutant, "why", e.Why}
	case domainevent.DetectionMapMissed:
		return "store miss", []any{"store", "map pass one", "key", e.Key, "argv", e.Argv}
	case domainevent.CoverageMapRan:
		return "coverage map", mapFields(e)
	case domainevent.CheckStarted:
		return "check start", []any{"file", e.File, "root", e.Root}
	case domainevent.CheckEnded:
		return "check", []any{"file", e.File, "verdict", e.Verdict, "cause", e.Cause, "ms", e.Took.Milliseconds(), "mutants_off", e.MutantsOff, "bindings_loads", e.BindingsLoads, "bindings_ms", e.BindingsTook.Milliseconds()}
	case domainevent.CheckStoppedAtRed:
		return "stopped at red", nil
	case domainevent.StoreLookupsCounted:
		return "store lookups", []any{"lookups", e.Lookups, "ms", e.Took.Milliseconds()}
	case domainevent.CheckpointEnded:
		return "checkpoint", []any{"base", e.Base, "verdict", e.Verdict, "cause", e.Cause, "ms", e.Took.Milliseconds(), "mutants_off", e.MutantsOff, "bindings_loads", e.BindingsLoads, "bindings_ms", e.BindingsTook.Milliseconds()}
	case domainevent.FirstPassRan:
		return "first pass", []any{"packages", e.Packages, "reached", e.Reached, "fallback", e.Fallback}
	case domainevent.LastGreenUpstreamMoved:
		return "last green upstream moved", []any{"old", e.Old, "new", e.New, "files", e.Files}
	case domainevent.SkipBaseRan:
		return "skip base run", []any{"units", e.Units, "ms", e.Took.Milliseconds()}
	case domainevent.BashBracketJudged:
		return "bash bracket", []any{"route", e.Route, "production", e.Production, "test", e.Test, "green_before", e.GreenBefore, "refs_moved", e.RefsMoved, "put_back", e.PutBack, "ms", e.Took.Milliseconds()}
	case domainevent.LostSinceHeld:
		return "lost since held", []any{"missed", e.Missed, "held", e.Held}
	case domainevent.ChangedTestsSinceJudged:
		return "changed tests since", []any{"tests", e.Tests, "last_green_mapped", e.LastGreenMapped, "map_ms", e.MapMs, "ms", e.Took.Milliseconds(), "cause", e.Cause}
	case domainevent.DeclarationsJudged:
		return "declarations", []any{"mutants", e.Mutants, "settled", e.Settled, "stored", e.Stored, "runs", e.Runs, "ms", e.Took.Milliseconds()}
	case domainevent.AffectedUnitsChosen:
		return "affected choice", append([]any{"gate", e.Gate, "picked", e.Picked, "last_green", e.LastGreen, "proven", e.Proven}, e.Clone.Field()...)
	case domainevent.ProvenMapDecided:
		return "proven map", []any{"gate", e.Gate, "asked", e.Asked, "last_green_units", e.LastGreenUnits, "ran", e.Ran, "saved", e.Saved, "why", e.Why, "missing", e.Missing}
	case domainevent.OrderUnknown:
		return "order unknown", []any{"reason", e.Reason, "packages", e.Packages}
	case domainevent.MapRefreshed:
		return "map refresh", append([]any{"ms", e.Took.Milliseconds(), "gate", e.Gate, "picked", e.Picked, "kept", e.Kept, "proven", e.Proven}, e.Clone.Field()...)
	case domainevent.LastGreenMapBehind:
		return "last green map behind", []any{"file", e.File, "ms", e.Took.Milliseconds()}
	case domainevent.StartRan:
		return "start", []any{"result", e.Result, "cause", e.Cause, "units", e.Units, "saved", e.Saved, "ms", e.Took.Milliseconds()}
	case domainevent.RerunRan:
		return "rerun", []any{"units", e.Units, "result", e.Result, "ms", e.Took.Milliseconds(), "problem", e.Problem}
	default:
		panic(fmt.Sprintf("the domain event %T has no line: add it to EventLine", e))
	}
}

// mapFields are the fields of the coverage map line. It has a cause only if
// an entry is stale by it, and the order only if one was built.
func mapFields(e domainevent.CoverageMapRan) []any {
	fields := []any{"ms", e.Took.Milliseconds(), "cached", string(e.Kind), "units", e.Units, "total", e.Total, "timed_out", e.TimedOut}
	if e.Problem != "" {
		fields = append(fields, "problem", e.Problem)
	}
	for _, c := range []struct {
		name    string
		entries int
	}{
		{"by_func", e.ByFunc},
		{"by_dir", e.ByDir},
		{"by_test", e.ByTest},
		{"by_read", e.ByRead},
		{"by_unseen", e.ByUnseen},
		{"by_decl", e.ByDecl},
		{"by_conv", e.ByConv},
		{"by_link", e.ByLink},
		{"whole_pkgs", e.WholePkgs},
		{"by_failed", e.ByFailed},
	} {
		if c.entries > 0 {
			fields = append(fields, c.name, c.entries)
		}
	}
	if e.OrderBuilds > 0 {
		fields = append(fields, "order_builds", e.OrderBuilds, "order_ms", e.OrderTook.Milliseconds())
	}
	return append(fields, timeFields(e.Times)...)
}

// timeFields are where the time of a map run went (#1511): the ms of each
// phase, and of the build and the list of each package. Nothing if it was not
// measured.
func timeFields(t *domainevent.MapTimes) []any {
	if t == nil {
		return nil
	}
	type pkg struct {
		Package string `json:"package"`
		BuildMs int64  `json:"build_ms"`
		ListMs  int64  `json:"list_ms"`
	}
	var pkgs []pkg
	for _, p := range t.Packages {
		pkgs = append(pkgs, pkg{p.Package, p.Build.Milliseconds(), p.List.Milliseconds()})
	}
	return []any{"build_ms", t.Build.Milliseconds(), "tests_ms", t.Tests.Milliseconds(), "sets_ms", t.Sets.Milliseconds(), "package_times", pkgs}
}
