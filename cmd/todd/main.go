package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "result" {
		l, _ := languageAt(os.Args[2])
		if problem := check.Result(vcsPort(), l, runner.LoadConfig(), os.Args[2]); problem != "" {
			fmt.Fprintln(os.Stderr, "todd-error: "+problem)
			exit(1)
		}
		return
	}
	if len(os.Args) == 4 && os.Args[1] == "check" {
		v := judge.Denied("todd-error", "todd could not read the new content from stdin")
		if content, err := io.ReadAll(os.Stdin); err == nil {
			l, _ := languageAt(os.Args[2])
			v, _ = profiled(wiredCheck)(vcsPort(), l, runner.LoadConfig(), os.Args[2], os.Args[3], string(content))
		}
		_ = json.NewEncoder(os.Stdout).Encode(v)
		return
	}
	if (len(os.Args) == 3 || len(os.Args) == 4) && os.Args[1] == "check-tree" {
		l, _ := languageAt(".")
		c := runner.WithProject(vcsPort(), runner.LoadConfig(), ".")
		kept := keptMapsOf(l, c)
		var v judge.Verdict
		if len(os.Args) == 4 { // a tree-ish, e.g. the staged tree (#280)
			v = check.CheckTreeOf(mapsBroker(kept), kept, vcsPort(), l, c, ".", os.Args[2], os.Args[3])
		} else {
			v = check.CheckTree(mapsBroker(kept), kept, vcsPort(), l, c, ".", os.Args[2])
		}
		_ = json.NewEncoder(os.Stdout).Encode(v)
		if v.Cause == "todd-error" {
			exit(2)
		}
		if v.Verdict == "deny" {
			exit(1)
		}
		return
	}
	switch strings.Join(os.Args[1:], " ") {
	case "hook pre":
	case "hook post":
		hookPost(vcsPort())
		return
	case "hook stop":
		return // no rules yet: allow
	default:
		fmt.Fprintln(os.Stderr, "usage: todd hook pre|post|stop  (Claude hook JSON on stdin)\n       todd result <dir>  (test result as JSON)\n       todd check <dir> <file>  (new content on stdin; verdict as JSON)")
		exit(2)
	}

	hookPre(profiled(wiredCheck), vcsPort())
}

// checker answers the question of an edit: may file get content? Beside the
// verdict it gives the domain events of its check (#1874).
type checker func(vcs.VCS, lang.Language, runner.Config, string, string, string) (judge.Verdict, []domainevent.Event)

// wiredCheck is check.CheckEvents as a checker, on the maps broker and the
// kept maps of the Configurator.
func wiredCheck(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) (judge.Verdict, []domainevent.Event) {
	c = runner.WithProject(vcs, c, root)
	kept := keptMapsOf(l, c)
	return check.CheckEvents(mapsBroker(kept), kept, vcs, l, c, root, file, content)
}

func hookPre(checkEdit checker, vcs vcs.VCS) bool {
	var in struct {
		ToolName  string    `json:"tool_name"`
		ToolInput toolInput `json:"tool_input"`
		ToolUseID string    `json:"tool_use_id"`
		Cwd       string    `json:"cwd"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		deny("todd-error", "todd could not parse the hook input ("+err.Error()+"): check the todd hook configuration")
		return true
	}

	switch in.ToolName {
	case "Bash":
		bashPre(in.ToolUseID, in.Cwd)
		return true
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
	default:
		return true // not a file edit: allowed
	}

	// Claude shim: turn the edit into file + new content, then ask the core.
	language, root := languageAt(filepath.Dir(in.ToolInput.FilePath))
	switch language.(type) {
	case golang.Go, toy.Toy:
	default:
		return true // not in a Go or toy project (per-edit PHP is out of scope, #276): allowed
	}
	if language.Classify(in.ToolInput.FilePath) == lang.Other {
		return true // docs, config: allowed
	}
	rel := realRel(root, in.ToolInput.FilePath)
	before, err := os.ReadFile(in.ToolInput.FilePath)
	if err != nil && (in.ToolName != "Write" || !errors.Is(err, os.ErrNotExist)) {
		deny("todd-error", "todd could not read the edited file ("+err.Error()+")")
		return true
	}
	after, err := applyTool(in.ToolName, string(before), in.ToolInput)
	if err != nil {
		deny("edit-not-applicable", "todd could not apply the edit ("+err.Error()+"): check the edit")
		return true
	}
	// The check's metrics lines go to the user too (systemMessage: ctrl+o).
	logFile, _ := os.CreateTemp("", "todd-log-") // none: Name panics, which blocks the edit
	_ = logFile.Close()
	defer func() { _ = os.Remove(logFile.Name()) }()
	c := runner.LoadConfig().LogTo(logFile.Name())
	c.Done = hookGone() // the client gone, the check stops (#934)
	v, events := checkEdit(vcs, language, c, root, rel, after)
	log, _ := os.ReadFile(logFile.Name())
	if v.Verdict == "deny" {
		deny(v.Cause, v.Reason, string(log))
		return true
	}
	// The hint says the tests' result now and the step (#173, #1451), which
	// mutants needed pass 2 (#250) and why a map rerun was wide (#1447).
	// No permissionDecision: "allow" would skip the user's permission prompt.
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":     "PreToolUse",
			"additionalContext": allowHint(language.Classify(in.ToolInput.FilePath), v, events),
		},
		"systemMessage": string(log),
	})
	return false
}

// deny writes a Claude PreToolUse deny decision. The reason starts with the
// cause code, so tools compare the code, never the prose. Exit code stays 0.
// If stdout fails, exit 2 (blocking error) so the edit is still denied.
// The check's log, if any, goes to the user (systemMessage: ctrl+o).
func deny(cause, prose string, log ...string) {
	reason := cause + ": " + prose
	err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		},
		"systemMessage": strings.Join(log, ""),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, reason)
		exit(2)
	}
}

func languageAt(dir string) (lang.Language, string) {
	for ; ; dir = filepath.Dir(dir) {
		for _, l := range languages {
			if _, err := os.Stat(filepath.Join(dir, l.manifest)); err == nil {
				return l.language(dir), dir
			}
		}
		if dir == filepath.Dir(dir) {
			return nil, ""
		}
	}
}

// realRel is file's name below root by the real paths (EvalSymlinks) of
// root and of the deepest directory of file that exists, so an edit
// through a directory link names the file it leads to (roborev 2140 #3).
// The file itself is not resolved. Through a link out of root the name
// is not local.
func realRel(root, file string) string {
	top, _ := filepath.EvalSymlinks(root) // root exists: languageAt found its manifest there
	dir, rest := filepath.Dir(file), filepath.Base(file)
	real, err := filepath.EvalSymlinks(dir)
	for err != nil { // a directory a Write makes: the part not there yet stays as it is
		dir, rest = filepath.Dir(dir), filepath.Join(filepath.Base(dir), rest)
		real, err = filepath.EvalSymlinks(dir)
	}
	rel, _ := filepath.Rel(top, filepath.Join(real, rest)) // both absolute: Rel cannot fail
	return rel
}

// exit ends the process: os.Exit, which tests of main swap.
var exit = os.Exit
