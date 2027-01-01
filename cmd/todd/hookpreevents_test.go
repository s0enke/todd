package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// The hint of the hook comes from the events of the check (#1874): a check
// that logs no line, but returns a wide map run, gives the hint.
func TestHookPreHintComesFromTheEventsOfTheCheck(t *testing.T) {
	t.Setenv("TODD_METRICS", "")
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "toy.mod"), "")
	silent := func(vcs.VCS, lang.Language, runner.Config, string, string, string) (judge.Verdict, []domainevent.Event) {
		return judge.Verdict{Verdict: "allow", Cause: "red", After: "red"}, []domainevent.Event{mapRun}
	}
	in := hookPayload(t, "Write", toolInput{FilePath: filepath.Join(dir, "calc_test.toy"), Content: "x\n"})
	out := tempFile(t, "")
	was, wasOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	defer func() { os.Stdin, os.Stdout = was, wasOut }()

	hookPre(silent, git.Adapter{})

	b, _ := os.ReadFile(out.Name())
	var got hookDecision
	decode(t, string(b), &got)
	want := "todd allow · tests now: RED (red phase: a test fails after this test edit)\n" +
		"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."
	if got := got.HookSpecificOutput.AdditionalContext; got != want {
		t.Errorf("hint %q, want %q", got, want)
	}
}
