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
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "result" {
		check.PrintResult(golang.Go{}, check.LoadConfig(), os.Args[2])
		return
	}
	if len(os.Args) == 4 && os.Args[1] == "check" {
		v := judge.Denied("todd-error", "todd could not read the new content from stdin")
		if content, err := io.ReadAll(os.Stdin); err == nil {
			v = check.Check(golang.Go{}, check.LoadConfig(), os.Args[2], os.Args[3], string(content))
		}
		_ = json.NewEncoder(os.Stdout).Encode(v)
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "check-tree" {
		v := check.CheckTree(golang.Go{}, check.LoadConfig(), ".", os.Args[2])
		_ = json.NewEncoder(os.Stdout).Encode(v)
		if v.Cause == "todd-error" {
			os.Exit(2)
		}
		if v.Verdict == "deny" {
			os.Exit(1)
		}
		return
	}
	switch strings.Join(os.Args[1:], " ") {
	case "hook pre":
	case "hook post", "hook stop":
		return // no rules yet: allow
	default:
		fmt.Fprintln(os.Stderr, "usage: todd hook pre|post|stop  (Claude hook JSON on stdin)\n       todd result <dir>  (test result as JSON)\n       todd check <dir> <file>  (new content on stdin; verdict as JSON)")
		os.Exit(2)
	}

	var in struct {
		ToolName  string    `json:"tool_name"`
		ToolInput toolInput `json:"tool_input"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		deny("todd-error", "todd could not parse the hook input ("+err.Error()+"): check the todd hook configuration")
		return
	}

	switch in.ToolName {
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
	default:
		return // not a file edit: allowed
	}

	// Claude shim: turn the edit into file + new content, then ask the core.
	var language lang.Language = golang.Go{}
	if language.Classify(in.ToolInput.FilePath) == lang.Other {
		return // docs, config: allowed
	}
	root := projectRoot(in.ToolInput.FilePath, language.Manifest())
	if root == "" {
		return // not in any project: allowed
	}
	rel, err := filepath.Rel(root, in.ToolInput.FilePath)
	if err != nil {
		deny("todd-error", "todd could not place the edited file in the project ("+err.Error()+")")
		return
	}
	before, err := os.ReadFile(in.ToolInput.FilePath)
	if err != nil && (in.ToolName != "Write" || !errors.Is(err, os.ErrNotExist)) {
		deny("todd-error", "todd could not read the edited file ("+err.Error()+")")
		return
	}
	after, err := applyTool(in.ToolName, string(before), in.ToolInput)
	if err != nil {
		deny("edit-not-applicable", "todd could not apply the edit ("+err.Error()+"): check the edit")
		return
	}
	v := check.Check(language, check.LoadConfig(), root, rel, after)
	if v.Verdict == "deny" {
		deny(v.Cause, v.Reason)
		return
	}
	// The hint says where the tree is now (#173). No permissionDecision:
	// "allow" would skip the user's permission prompt.
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":     "PreToolUse",
			"additionalContext": "todd allow: " + v.Cause + " · after: " + v.After,
		},
	})
}

// projectRoot is the nearest folder above file holding manifest, or "".
func projectRoot(file, manifest string) string {
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, manifest)); err == nil {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
}

// deny writes a Claude PreToolUse deny decision. The reason starts with the
// cause code, so tools compare the code, never the prose. Exit code stays 0.
// If stdout fails, exit 2 (blocking error) so the edit is still denied.
func deny(cause, prose string) {
	reason := cause + ": " + prose
	err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, reason)
		os.Exit(2)
	}
}

var languages = []struct {
	manifest string
	language lang.Language
}{{"go.mod", golang.Go{}}}

func languageAt(dir string) (lang.Language, string) {
	for ; ; dir = filepath.Dir(dir) {
		for _, l := range languages {
			if _, err := os.Stat(filepath.Join(dir, l.manifest)); err == nil {
				return l.language, dir
			}
		}
		if dir == filepath.Dir(dir) {
			return nil, ""
		}
	}
}
