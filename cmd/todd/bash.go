package main

import (
	"encoding/json"
	"os"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// bashPre brackets Bash call id before it (#1468): it snapshots the tree
// of the Go or toy project at cwd. A snapshot that fails denies the call,
// as todd could not judge it after.
func bashPre(id, cwd string) {
	_, s, _, ok, err := bashStore(cwd)
	if !ok {
		return
	}
	if err == nil {
		err = s.Snapshot(id)
	}
	if err != nil {
		deny("todd-error", "todd could not snapshot the tree before the Bash call ("+err.Error()+")")
	}
}

// hookPost answers a PostToolUse or PostToolUseFailure hook: a Bash call's
// code changes the bracket puts back are named (#1468), and a write the
// check allows is answered as an allowed Write: the hint as context, the
// check's log as systemMessage (#1545). A change the tree check keeps
// gets its cause as context, with no log.
func hookPost(vcs vcs.VCS) {
	var in struct {
		HookEventName string `json:"hook_event_name"`
		ToolName      string `json:"tool_name"`
		ToolUseID     string `json:"tool_use_id"`
		Cwd           string `json:"cwd"`
	}
	_ = json.NewDecoder(os.Stdin).Decode(&in) // broken input names no Bash call: pre denied it already
	if in.ToolName != "Bash" {
		return
	}
	a := bashPost(vcs, in.ToolUseID, in.Cwd)
	switch {
	case a.reason != "":
		answerPost(in.HookEventName, a.reason)
	case a.context != "": // kept: the hint or cause to Claude, a write's check log to the user
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
			"hookSpecificOutput": map[string]string{"hookEventName": in.HookEventName, "additionalContext": a.context},
			"systemMessage":      a.log,
		})
	}
}

// bashAnswer is the bracket's answer to a Bash call: the reason its code
// changes went back, or, when they stay, the context for Claude and the
// log for the user; all "" for silence.
type bashAnswer struct{ reason, context, log string }

// bashPost brackets Bash call id after it: it compares the tree with the
// snapshot before, and puts the call's code changes back when the rule
// says so: on a green tree, when the tree check denies the tree after
// against the tree before (#1469). Its reason says why they went back,
// "" when they stay; a failure is a todd-error. A call that changed code
// writes one metrics line.
func bashPost(vcs vcs.VCS, id, cwd string) bashAnswer {
	root, s, language, ok, err := bashStore(cwd)
	if !ok {
		return bashAnswer{}
	}
	c := runner.WithProject(vcs, loadConfig(), root)
	store := keptMapsOf(language, c)
	return judgeBash(mapsBroker(store), store, vcs, root, s, language, c, id, err)
}

// judgeBash is bashPost on store s of the project at root in language,
// with config cfg; err says s has no place. check.JudgeBash judges the
// call (#1545).
func judgeBash(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, root string, s vcs.Store, language lang.Language, cfg runner.Config, id string, err error) bashAnswer {
	if err != nil {
		return bashAnswer{reason: "todd-error: todd could not compare the tree after the Bash call (" + err.Error() + ")"}
	}
	shown := newShownLines()
	cfg.Events = both{cfg.Events, shown}
	b := check.JudgeBash(broker, kept, vcs, language, cfg, root, s, id)
	switch {
	case b.Reason != "":
		return bashAnswer{reason: b.Reason}
	case b.Route == "write": // the check's metrics lines go to the user too, as an Edit's do
		return bashAnswer{context: allowHint(b.Kind, b.Verdict, b.Events), log: shown.String()}
	case b.Verdict.Cause != "": // the tree check kept it
		return bashAnswer{context: "todd judged this Bash change: kept, " + b.Verdict.Cause}
	}
	return bashAnswer{}
}

// bashStore is the bracket of the Go or toy project at root, found from
// cwd, with the Configurator's store beside the project's cache; ok false
// elsewhere. err says the store has no place (no cache dir), which the
// bracket can't do without.
func bashStore(cwd string) (root string, s vcs.Store, language lang.Language, ok bool, err error) {
	language, root = languageAt(cwd)
	switch language.(type) {
	case golang.Go, toy.Toy:
	default:
		return "", nil, nil, false, nil
	}
	dir, err := cachedir.Path(root, "bracket")
	return root, bracketStore(root, dir), language, true, err
}

// answerPost writes the answer to a post hook: PostToolUse blocks with
// reason; PostToolUseFailure, whose call failed, has nothing to block and
// gives reason as context.
func answerPost(event, reason string) {
	var answer any = map[string]string{"decision": "block", "reason": reason}
	if event == "PostToolUseFailure" {
		answer = map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": event, "additionalContext": reason}}
	}
	_ = json.NewEncoder(os.Stdout).Encode(answer)
}
