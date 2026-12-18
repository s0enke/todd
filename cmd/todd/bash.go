package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/bracket"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// bashPre brackets Bash call id before it (#1468): it snapshots the tree
// of the Go or toy project at cwd. A snapshot that fails denies the call,
// as todd could not judge it after.
func bashPre(id, cwd string) {
	s, _, ok, err := bashStore(cwd)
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
func hookPost() {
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
	a := bashPost(in.ToolUseID, in.Cwd)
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
func bashPost(id, cwd string) bashAnswer {
	s, language, ok, err := bashStore(cwd)
	if !ok {
		return bashAnswer{}
	}
	return judgeBash(s, language, runner.LoadConfig(), id, err)
}

// judgeBash is bashPost on store s of a project in language, with config
// cfg; err says s has no place.
func judgeBash(s bracket.Store, language lang.Language, cfg runner.Config, id string, err error) bashAnswer {
	start := time.Now()
	code := func(path string) bool { return language.Classify(path) != lang.Other }
	var c bracket.Call
	if err == nil {
		c, err = s.Compare(id, code)
	}
	if err != nil {
		return bashAnswer{reason: "todd-error: todd could not compare the tree after the Bash call (" + err.Error() + ")"}
	}
	if len(c.Changes) == 0 {
		return bashAnswer{}
	}
	var last bracket.Green // none: no last green yet
	if r, ok := base.Load(s.Root); ok {
		last = r
	}
	checked := false // the tree check ran: the tree was green before
	var a bashAnswer
	treeCheck := func(before, after string) (cause, reason string, err error) {
		checked = true
		// A base WithBase can't make leaves this todd-error, joined to its error.
		v := judge.Denied("todd-error", "todd could not make a commit of the tree before the Bash call")
		baseErr := s.WithBase(before, func(base string) { v = check.CheckTreeOf(language, cfg, s.Root, base, after) })
		a.context = "todd judged this Bash change: kept, " + v.Cause // stays only when it is kept
		cause, reason, err = treeVerdict(v)
		return cause, reason, errors.Join(baseErr, err)
	}
	route := "tree"
	write := func(ch bracket.Change) string { // #1545: put back, judged, and back again on an allow
		route = "write"
		// The check's metrics lines go to the user too, as an Edit's do.
		logFile, err := os.CreateTemp("", "todd-log-")
		if err != nil { // the call has run: it goes back unjudged
			return "todd-error: " + ch.Path + " put back: todd could not make the check's log file (" + err.Error() + ")"
		}
		_ = logFile.Close()
		defer func() { _ = os.Remove(logFile.Name()) }()
		v := check.BashWrite(language, cfg.LogTo(logFile.Name()), s, c)
		if v.Verdict != "allow" {
			return v.Cause + ": " + ch.Path + " put back: " + v.Reason
		}
		log, _ := os.ReadFile(logFile.Name())
		a.context, a.log = allowHint(v, log, s.Root), string(log)
		return ""
	}
	a.reason = bracket.JudgeCall(c, last, s.Root, code, func(path string) ([]byte, error) { return s.File(c.Before, path) }, write, treeCheck)
	putBack := a.reason != ""
	if putBack {
		a.reason = putBackReason(a.reason, s.PutBack(c))
	}
	kinds := map[lang.Kind]int{}
	for _, ch := range c.Changes {
		kinds[language.Classify(ch.Path)]++
	}
	cfg.LogLine("bash bracket", "route", route, "production", kinds[lang.Production], "test", kinds[lang.Test],
		"green_before", checked, "refs_moved", c.RefsMoved, "put_back", putBack, "ms", time.Since(start).Milliseconds())
	return a
}

// putBackReason is the answer to a put-back for reason that ended with
// err: a todd-error when it failed.
func putBackReason(reason string, err error) string {
	if err != nil {
		return "todd-error: todd could not put back the Bash call's code changes (" + err.Error() + ")"
	}
	return reason
}

// treeVerdict is v, a tree check's verdict, as the bracket takes it: an
// allow keeps the call, a deny gives its cause and reason, and a
// todd-error is an error.
func treeVerdict(v judge.Verdict) (cause, reason string, err error) {
	switch {
	case v.Cause == "todd-error":
		return "", "", errors.New(v.Reason)
	case v.Verdict == "allow":
		return "", "", nil
	}
	return v.Cause, v.Reason, nil
}

// bashStore is the bracket of the Go or toy project at cwd, with its store
// beside the project's cache; ok false elsewhere. err says the store has
// no place (no cache dir), which the bracket can't do without.
func bashStore(cwd string) (s bracket.Store, language lang.Language, ok bool, err error) {
	language, root := languageAt(cwd)
	switch language.(type) {
	case golang.Go, toy.Toy:
	default:
		return s, nil, false, nil
	}
	dir, err := covcache.Path(root, "bracket")
	return bracket.Store{Root: root, Dir: dir}, language, true, err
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
