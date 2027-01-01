// Package logfile gives each domain event its line in the log (#1874). The
// runner imports it until the cut (#1888): until then the runner writes the
// lines.
package logfile

import (
	"fmt"

	"github.com/s0enke/todd/internal/domainevent"
)

// EventLine is the line of e: the name and the key/value pairs. An event
// type with no line is a programming error, so it panics.
func EventLine(e domainevent.Event) (string, []any) {
	switch e := e.(type) {
	case domainevent.MutantNeededPassTwo:
		return "pass 2 mutant", []any{"file", e.File, "line", e.Line, "mutator", e.Mutator, "id", e.ID, "units", e.Units, "survived", e.Survived, "package", e.Package, "test", e.Test, "ms", e.Took.Milliseconds()}
	case domainevent.DetectionMapKeyNotUsed:
		return e.Key + " key not used", []any{"package", e.Package, "function", e.Function, "mutant", e.Mutant, "why", e.Why}
	case domainevent.DetectionMapMissed:
		return "store miss", []any{"store", "map pass one", "key", e.Key, "argv", e.Argv}
	case domainevent.CoverageMapRan:
		return "coverage map", mapFields(e)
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
