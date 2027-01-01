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

// The hint of an allowed edit names the step by the kind of the edited
// file (#1451): the same verdict, red after red, is a test still failing
// for production code and a failing test for a test file.
func TestHookPreHintNamesTheStepByTheKindOfTheFile(t *testing.T) {
	t.Setenv("TODD_METRICS", "")
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "toy.mod"), "")
	stillRed := func(vcs.VCS, lang.Language, runner.Config, string, string, string) (judge.Verdict, []domainevent.Event) {
		return judge.Verdict{Verdict: "allow", Cause: "red", After: "red"}, nil
	}
	for file, want := range map[string]string{
		"calc.toy":      "todd allow · tests now: RED (red phase: a test still fails; make it pass next)",
		"calc_test.toy": "todd allow · tests now: RED (red phase: a test fails after this test edit)",
	} {
		t.Run(file, func(t *testing.T) {
			in := hookPayload(t, "Write", toolInput{FilePath: filepath.Join(dir, file), Content: "x\n"})
			out := tempFile(t, "")
			was, wasOut := os.Stdin, os.Stdout
			os.Stdin, os.Stdout = in, out
			defer func() { os.Stdin, os.Stdout = was, wasOut }()

			hookPre(stillRed, git.Adapter{})

			b, _ := os.ReadFile(out.Name())
			var got hookDecision
			decode(t, string(b), &got)
			if got := got.HookSpecificOutput.AdditionalContext; got != want {
				t.Errorf("hint %q, want %q", got, want)
			}
		})
	}
}
