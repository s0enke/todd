package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// On a green tree, an edit that leaves the code as it is needs no run, so the
// pre hook allows it without a temp dir too, and shows the line of its check
// (#1887).
func TestHookPreAllowsACodeUnchangedEditWithoutATempDir(t *testing.T) {
	dir, _ := bashProject(t)
	bashGreen(t, dir, bashFiles) // else the check makes a start, which needs a temp dir
	payload, err := json.Marshal(map[string]any{"tool_name": "Edit", "tool_input": toolInput{
		FilePath: filepath.Join(dir, "calc.toy"), OldString: bashFiles["calc.toy"], NewString: bashFiles["calc.toy"] + "# a note\n",
	}})
	if err != nil {
		t.Fatal(err)
	}
	stdin := tempFile(t, string(payload))
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	out, _, code := mainRun(t, dir, stdin, nil, "hook", "pre")

	var got struct{ SystemMessage string }
	decode(t, out, &got)
	if want := `"msg":"check","file":"calc.toy","verdict":"allow","cause":"code-unchanged"`; code != -1 || !strings.Contains(got.SystemMessage, want) {
		t.Errorf("exit %d, answer %q; want an allow that shows %s", code, out, want)
	}
}
