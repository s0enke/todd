package main

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// noCacheDir is a committed toy project where todd finds no cache dir, so
// the bracket has nowhere to keep its store.
func noCacheDir(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	return fixture.Committed(t, bashFiles)
}

// Without a store dir pre can't snapshot: a todd-error deny, not a project
// left unbracketed (#1468: fail closed).
func TestBashPreWithoutAStoreDirDenies(t *testing.T) {
	dir := noCacheDir(t)

	out, _, _ := mainRun(t, dir, bashHook(t, "PreToolUse", "Bash", "toolu_1", dir), nil, "hook", "pre")

	var got hookDecision
	decode(t, out, &got)
	if d := got.HookSpecificOutput; d.PermissionDecision != "deny" || !strings.HasPrefix(d.PermissionDecisionReason, "todd-error: ") {
		t.Errorf("answer %q, want a todd-error deny", out)
	}
}

// Without a store dir post can't compare: a todd-error block.
func TestBashPostWithoutAStoreDirBlocks(t *testing.T) {
	dir := noCacheDir(t)

	out, _, _ := mainRun(t, dir, bashHook(t, "PostToolUse", "Bash", "toolu_1", dir), nil, "hook", "post")

	var got bashPostAnswer
	decode(t, out, &got)
	if got.Decision != "block" || !strings.HasPrefix(got.Reason, "todd-error: ") {
		t.Errorf("answer %q, want a todd-error block", out)
	}
}
