package check

import (
	"errors"
	"os"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/bracket"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/vcs"
)

// Bash is the bracket's judgment of a Bash call (#1468, #1545).
type Bash struct {
	Route   string        // "write": judged as a Write of its one code file; "tree": the tree check's rule
	Verdict judge.Verdict // the write route's check verdict, or the tree check's
	Reason  string        // why the call's code changes went back, or a todd-error that it can't be compared or put back, its changes (partly) left; "" when they stay
	Log     []byte        // the write route's check log
}

// JudgeBash judges Bash call id of the project in language l, from its
// snapshot in store s, with config cfg. A call that changed code writes
// one metrics line.
func JudgeBash(mapsfor base.MapsBuilder, kept runport.KeptMaps, vcs vcs.VCS, l lang.Language, cfg runner.Config, s bracket.Store, id string) Bash {
	start := time.Now()
	code := func(path string) bool { return l.Classify(path) != lang.Other }
	c, err := s.Compare(id, code)
	if err != nil {
		return Bash{Reason: "todd-error: todd could not compare the tree after the Bash call (" + err.Error() + ")"}
	}
	if len(c.Changes) == 0 {
		return Bash{}
	}
	var last bracket.Green // none: no last green yet
	if r, ok := base.Load(s.Root); ok {
		last = r
	}
	b := Bash{Route: "tree"}
	checked := false // the tree check ran: the tree was green before
	tree := func(before, after string) (cause, reason string, err error) {
		checked = true
		baseErr := s.WithBase(before, func(base string) { b.Verdict = CheckTreeOf(mapsfor, kept, vcs, l, cfg, s.Root, base, after) })
		cause, reason, err = treeVerdict(b.Verdict)
		return cause, reason, errors.Join(baseErr, err)
	}
	write := func(ch bracket.Change) string {
		b.Route = "write"
		// The check's metrics lines go to the user too, as an Edit's do.
		logFile, err := os.CreateTemp("", "todd-log-")
		if err != nil { // the call has run: it goes back unjudged
			return "todd-error: " + ch.Path + " put back: todd could not make the check's log file (" + err.Error() + ")"
		}
		_ = logFile.Close()
		defer func() { _ = os.Remove(logFile.Name()) }()
		b.Verdict = BashWrite(mapsfor, kept, vcs, l, cfg.LogTo(logFile.Name()), s, c)
		if b.Verdict.Verdict != "allow" {
			return b.Verdict.Cause + ": " + ch.Path + " put back: " + b.Verdict.Reason
		}
		b.Log, _ = os.ReadFile(logFile.Name())
		return ""
	}
	b.Reason = bracket.JudgeCall(vcs, c, last, s.Root, code, func(path string) ([]byte, error) { return s.File(c.Before, path) }, write, tree)
	putBack := b.Reason != ""
	if putBack {
		b.Reason = putBackReason(b.Reason, s.PutBack(c))
	}
	kinds := map[lang.Kind]int{}
	for _, ch := range c.Changes {
		kinds[l.Classify(ch.Path)]++
	}
	cfg.LogLine("bash bracket", "route", b.Route, "production", kinds[lang.Production], "test", kinds[lang.Test],
		"green_before", checked, "refs_moved", c.RefsMoved, "put_back", putBack, "ms", time.Since(start).Milliseconds())
	return b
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
