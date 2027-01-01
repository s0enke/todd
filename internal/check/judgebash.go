package check

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/bracket"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Bash is the bracket's judgment of a Bash call (#1468, #1545).
type Bash struct {
	Route   string              // "write": judged as a Write of its one code file; "tree": the tree check's rule
	Kind    lang.Kind           // the write route's file: production or test code
	Verdict judge.Verdict       // the write route's check verdict, or the tree check's
	Reason  string              // why the call's code changes went back, or a todd-error that it can't be compared or put back, its changes (partly) left; "" when they stay
	Log     []byte              // the write route's check log
	Events  []domainevent.Event // the domain events of the write route's check, in the order they happened
}

// JudgeBash judges Bash call id of the project at root in language l,
// from its snapshot in store s behind the VCS port, with config cfg. A
// call that changed code writes one metrics line.
func JudgeBash(broker runner.MapsBroker, kept testrun.KeptMaps, v vcs.VCS, l lang.Language, cfg runner.Config, root string, s vcs.Store, id string) Bash {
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
	if r, ok := base.Load(root); ok {
		last = r
	}
	b := Bash{Route: "tree"}
	checked := false // the tree check ran: the tree was green before
	tree := func(before, after string) (cause, reason string, err error) {
		checked = true
		baseErr := s.WithBase(before, func(base string) { b.Verdict = CheckTreeOf(broker, kept, v, l, cfg, root, base, after) })
		cause, reason, err = treeVerdict(b.Verdict)
		return cause, reason, errors.Join(baseErr, err)
	}
	write := func(ch vcs.Change) string {
		b.Route, b.Kind = "write", l.Classify(ch.Path)
		// The check's metrics lines go to the user too, as an Edit's do.
		logFile, err := os.CreateTemp("", "todd-log-")
		if err != nil { // the call has run: it goes back unjudged
			return "todd-error: " + ch.Path + " put back: todd could not make the check's log file (" + err.Error() + ")"
		}
		_ = logFile.Close()
		defer func() { _ = os.Remove(logFile.Name()) }()
		b.Verdict, b.Events = recorded(cfg.LogTo(logFile.Name()), func(cfg runner.Config) judge.Verdict {
			return BashWrite(broker, kept, v, l, cfg, root, s, c)
		})
		if b.Verdict.Verdict != "allow" {
			return b.Verdict.Cause + ": " + ch.Path + " put back: " + b.Verdict.Reason
		}
		b.Log, _ = os.ReadFile(logFile.Name())
		return ""
	}
	b.Reason = bracket.JudgeCall(v, c, last, root, code, func(path string) ([]byte, error) { return s.File(c.Before, path) }, write, tree)
	putBack := b.Reason != ""
	if putBack {
		b.Reason = putBackReason(b.Reason, s.PutBack(c))
	}
	if checked && !putBack && b.Verdict.Cause != "skipped" {
		treeRecorded(kept, v, l, cfg, root, c, b.Verdict.Cause)
	}
	kinds := map[lang.Kind]int{}
	for _, ch := range c.Changes {
		kinds[l.Classify(ch.Path)]++
	}
	cfg.LogLine("bash bracket", "route", b.Route, "production", kinds[lang.Production], "test", kinds[lang.Test],
		"green_before", checked, "refs_moved", c.RefsMoved, "put_back", putBack, "ms", time.Since(start).Milliseconds())
	return b
}

// treeRecorded moves the record of the project at root to the tree on disk
// after call c, kept by the tree check with cause (#1565). That check keeps
// only a green tree, so the call is a green step, and the record moves as an
// edit's green verdict moves it (base.Recorded). The check's runs were in
// a temp dir whose maps are gone, so the map beside the record is then
// mapped on the tree on disk (base.LastGreenMapped): the next refactor
// reads it. A run with a problem leaves the map behind; the next check that
// reads it says so. A skipped check ran nothing and moves nothing.
//
// A code-unchanged check ran nothing either, so the record and its map stay
// unless every file that differs from the record is one of the call's
// (roborev 2827): the record takes no content that no run saw. The call's
// changes are code files only, and greenBefore let no other code file
// differ, so this means no file that is no code differs from the record.
// Known gap: the next tree call then finds a tree that is not green.
func treeRecorded(kept testrun.KeptMaps, v vcs.VCS, l lang.Language, cfg runner.Config, root string, c vcs.Call, cause string) {
	if cause == "code-unchanged" {
		r, _ := base.Load(root)
		called := map[string]bool{}
		for _, ch := range c.Changes {
			called[ch.Path] = true
		}
		for _, f := range r.ChangedBy(v, root) {
			if !called[f] {
				return
			}
		}
	}
	path := c.Changes[0].Path // any one of the call's files: the record is of the tree on disk
	content := runner.Removed
	if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path))); err == nil {
		content = string(b)
	}
	cfg = runner.WithProject(v, cfg, root)
	base.Recorded(kept, v, l, cfg, root, path, content, judge.Allowed(cause, judge.State{Result: lang.Green}))
	_ = base.LastGreenMapped(kept, v, l, cfg, root)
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
