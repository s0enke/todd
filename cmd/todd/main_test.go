package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The hook shows the user what the check logged, in systemMessage (ctrl+o),
// also for a deny. A TODD_DEADLINE that is no duration denies at once.
func TestHookPreShowsCheckLog(t *testing.T) {
	t.Setenv("TODD_DEADLINE", "soon")
	t.Setenv("TODD_METRICS", "")
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc_test.go": "package calc\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	payload, _ := json.Marshal(map[string]any{"tool_name": "Edit", "tool_input": toolInput{
		FilePath: filepath.Join(dir, "calc_test.go"), OldString: "package calc\n", NewString: "package calc\n\n",
	}})
	stdin, stdout := filepath.Join(t.TempDir(), "in"), filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(stdin, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	in, _ := os.Open(stdin)
	out, _ := os.Create(stdout)
	was, wasOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	defer func() { os.Stdin, os.Stdout = was, wasOut }()

	hookPre()

	b, _ := os.ReadFile(stdout)
	var got struct{ SystemMessage string }
	_ = json.Unmarshal(b, &got)
	if want := `"msg":"check","file":"calc_test.go","verdict":"deny","cause":"todd-error"`; !strings.Contains(got.SystemMessage, want) {
		t.Errorf("systemMessage has no %s: %q", want, b)
	}
}
