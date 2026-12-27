package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// wide is how many units the largest stale cause of a map rerun reruns
// for an allow on red or amber to say why (#1447, the line of #1446).
const wide = 200

// changedBy says what changed for each stale cause the hint names.
var changedBy = []struct{ cause, what string }{
	{"by_dir", "declarations"},
	{"by_func", "functions"},
	{"by_unseen", "lines"},
	{"by_decl", "constants and types"},
	{"by_conv", "types converted to an interface"},
}

// allowHint is the hint of an allow v whose check logged log: allowContext,
// and the wide rerun's line (#1447).
func allowHint(v judge.Verdict, log []byte) string {
	s := allowContext(v, log)
	if v.Cause == "committed-content" { // what the check said, and the last green stays (#1575)
		s += "\ntodd: " + v.Reason
	}
	if h := wideHint(v, log); h != "" {
		s += "\n" + h
	}
	return s
}

// editHint is the hint of an allow v, whose check logged log, of an edit to
// a file of this kind: stepHint (#1451), then its notes.
func editHint(kind lang.Kind, v judge.Verdict, log []byte) string {
	s := stepHint(kind, v) + pass2Hint(log)
	if v.Cause == "committed-content" { // what the check said, and the last green stays (#1575)
		s += "\ntodd: " + v.Reason
	}
	if h := wideHint(v, log); h != "" {
		s += "\n" + h
	}
	return s
}

// wideHint is the hint of an allow on red or amber whose check reran a
// wide part of the coverage map, from the check log's widest stale map run
// line: its units and its largest cause (#1447). It says nothing of later
// checks: what they rerun depends on whether this one saved a proven map
// (Q140, #1771). Else "".
func wideHint(v judge.Verdict, log []byte) string {
	if result, _, _ := strings.Cut(v.After, "/"); result == lang.Green.String() {
		return ""
	}
	var run map[string]any
	units := 0.0
	for d := json.NewDecoder(bytes.NewReader(log)); d.More(); {
		var rec map[string]any
		if d.Decode(&rec) != nil {
			break // a torn line ends what can be read
		}
		if n, _ := rec["units"].(float64); rec["msg"] == "coverage map" && rec["cached"] == "stale" && n > units {
			run, units = rec, n
		}
	}
	cause, what, most := "", "", 0.0
	for _, c := range changedBy {
		if n, _ := run[c.cause].(float64); n > most {
			cause, what, most = c.cause, c.what, n
		}
	}
	if most < wide {
		return ""
	}
	return fmt.Sprintf("todd: this check reran %d tests: %s changed (%s: %d tests).", int(units), what, cause, int(most))
}
