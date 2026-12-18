package check

import (
	"os"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/bracket"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Bash is the bracket's judgment of a Bash call (#1468, #1545).
type Bash struct {
	Route   string        // "write": judged as a Write of its one code file; "tree": the tree check's rule
	Verdict judge.Verdict // the write route's check verdict, or the tree check's
	Reason  string        // why the call's code changes went back; "" when they stay
	Log     []byte        // the write route's check log
}

// JudgeBash judges Bash call id of the project in language l, from its
// snapshot in store s, with config cfg.
func JudgeBash(l lang.Language, cfg runner.Config, s bracket.Store, id string) Bash {
	code := func(path string) bool { return l.Classify(path) != lang.Other }
	c, _ := s.Compare(id, code)
	var last bracket.Green // none: no last green yet
	if r, ok := base.Load(s.Root); ok {
		last = r
	}
	b := Bash{Route: "tree"}
	tree := func(before, after string) (cause, reason string, err error) {
		err = s.WithBase(before, func(base string) { b.Verdict = CheckTreeOf(l, cfg, s.Root, base, after) })
		if b.Verdict.Verdict == "allow" {
			return "", "", err
		}
		return b.Verdict.Cause, b.Verdict.Reason, err
	}
	write := func(ch bracket.Change) string {
		b.Route = "write"
		// The check's metrics lines go to the user too, as an Edit's do.
		logFile, _ := os.CreateTemp("", "todd-log-")
		_ = logFile.Close()
		defer func() { _ = os.Remove(logFile.Name()) }()
		b.Verdict = BashWrite(l, cfg.LogTo(logFile.Name()), s, c)
		if b.Verdict.Verdict != "allow" {
			return b.Verdict.Cause + ": " + ch.Path + " put back: " + b.Verdict.Reason
		}
		b.Log, _ = os.ReadFile(logFile.Name())
		return ""
	}
	b.Reason = bracket.JudgeCall(c, last, s.Root, code, func(path string) ([]byte, error) { return s.File(c.Before, path) }, write, tree)
	if b.Reason != "" {
		_ = s.PutBack(c)
	}
	return b
}
