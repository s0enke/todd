package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// The hint of an allow has a line of its own that says that the check made a
// start, with its result (#1700).
func TestAllowHintNamesTheStart(t *testing.T) {
	v := judge.Verdict{Verdict: "allow", Cause: "red", After: "red"}
	without := allowHint(lang.Test, v, nil)

	got := allowHint(lang.Test, v.WithStart("green"), nil)

	if want := without + "\n" + judge.StartLine("green"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
