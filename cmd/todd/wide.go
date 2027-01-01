package main

import (
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// wide is how many units the largest stale cause of a map rerun reruns
// for an allow on red or amber to say why (#1447, the line of #1446).
const wide = 200

// changedBy says what changed for each stale cause the hint names, and how
// many entries of a map run it made stale.
var changedBy = []struct {
	cause, what string
	of          func(domainevent.CoverageMapRan) int
}{
	{"by_dir", "declarations", func(r domainevent.CoverageMapRan) int { return r.ByDir }},
	{"by_func", "functions", func(r domainevent.CoverageMapRan) int { return r.ByFunc }},
	{"by_unseen", "lines", func(r domainevent.CoverageMapRan) int { return r.ByUnseen }},
	{"by_decl", "constants and types", func(r domainevent.CoverageMapRan) int { return r.ByDecl }},
	{"by_conv", "types converted to an interface", func(r domainevent.CoverageMapRan) int { return r.ByConv }},
	{"by_read", "data files", func(r domainevent.CoverageMapRan) int { return r.ByRead }},
}

// allowHint is the hint of an allow v, whose check emitted events, of an
// edit to a file of this kind: stepHint (#1451), then its notes.
func allowHint(kind lang.Kind, v judge.Verdict, events []domainevent.Event) string {
	s := stepHint(kind, v) + pass2Hint(events)
	if v.Cause == "committed-content" { // what the check said, and the last green stays (#1575)
		s += "\ntodd: " + v.Reason
	}
	if v.Start != "" {
		s += "\n" + judge.StartLine(v.Start)
	}
	if h := wideHint(v, events); h != "" {
		s += "\n" + h
	}
	return s
}

// wideHint is the hint of an allow on red or amber whose check reran a
// wide part of the coverage map, from the widest stale map run among the
// check's events: its units and its largest cause (#1447). It says nothing
// of later checks: what they rerun depends on whether this one saved a
// proven map (Q140, #1771). Else "".
func wideHint(v judge.Verdict, events []domainevent.Event) string {
	if result, _, _ := strings.Cut(v.After, "/"); result == lang.Green.String() {
		return ""
	}
	var run domainevent.CoverageMapRan
	for _, e := range events {
		if r, ok := e.(domainevent.CoverageMapRan); ok && r.Kind == domainevent.MapStale && r.Units > run.Units {
			run = r
		}
	}
	var cause, what string
	var most int
	for _, c := range changedBy {
		if n := c.of(run); n > most {
			cause, what, most = c.cause, c.what, n
		}
	}
	if most < wide {
		return ""
	}
	return fmt.Sprintf("todd: this check reran %d tests: %s changed (%s: %d tests).", run.Units, what, cause, most)
}
