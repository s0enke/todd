package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// ConfigFrom reads the config from KEY=VALUE pairs instead of the process
// env (#174): in-process checks in parallel each get their own.
func TestConfigFrom(t *testing.T) {
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=7s", "TODD_MUTATION_TIMEOUT=3s", "TODD_EXEC=env X=1", "TODD_DEADLINE=8s", "TODD_CACHE=/srv/todd-cache"})
	if c.TestTimeout != "7s" || c.MutationTimeout != "3s" || c.ExecPrefix != "env X=1" || c.Deadline != "8s" || c.Cache != "/srv/todd-cache" || len(c.Env) != 0 {
		t.Errorf("got %+v", c)
	}
	// 9m: below the plugin's 600 s hook timeout (TestProjectHooksMatchPluginHooks).
	if d := runner.ConfigFrom(nil); d.TestTimeout != "5m" || d.MutationTimeout != "4m" || d.ExecPrefix != "" || d.Deadline != "9m" {
		t.Errorf("defaults: got %+v", d)
	}
}

// Other pairs go to every tool run, e.g. a marker file a fixture's test
// writes.
func TestConfigFromPassesOtherEnvToTools(t *testing.T) {
	c := runner.ConfigFrom([]string{"MARK=hello"})

	out, _, _, err := c.RunWithin(t.TempDir(), 10*time.Second, []string{"sh", "-c", "echo $MARK"})

	if err != nil || string(out) != "hello\n" {
		t.Errorf("got %q, %v, want \"hello\\n\"", out, err)
	}
}

// A check appends one line with its verdict, its cause and how long it took
// (#75), also when it ends early.
func TestCheckAppendsMetricsLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.ConfigFrom([]string{"TODD_METRICS=" + path})

	Check(nil, c, t.TempDir(), "calc.go", "")

	data, _ := os.ReadFile(path)
	var rec struct {
		Msg, File, Verdict, Cause string
		Ms                        *int64
	}
	if err := json.Unmarshal(data, &rec); err != nil || rec.Msg != "check" || rec.File != "calc.go" || rec.Verdict != "deny" || rec.Cause != "todd-error" || rec.Ms == nil {
		t.Errorf("got %q (%v), want one check line: calc.go, deny, todd-error, ms", data, err)
	}
}

// A check also appends its lines to the file the hook shows, without a
// metrics file.
func TestCheckAppendsToLogFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.jsonl")

	Check(nil, runner.ConfigFrom(nil).LogTo(path), t.TempDir(), "calc.go", "")

	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"msg":"check","file":"calc.go","verdict":"deny","cause":"todd-error"`) {
		t.Errorf("got log %q, want the check line", data)
	}
}

// A checkpoint appends one line too, with its base instead of a file.
func TestCheckTreeAppendsMetricsLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.ConfigFrom([]string{"TODD_METRICS=" + path})

	CheckTree(nil, c, t.TempDir(), "HEAD")

	data, _ := os.ReadFile(path)
	var rec struct {
		Msg, Base, Verdict, Cause string
		Ms                        *int64
	}
	if err := json.Unmarshal(data, &rec); err != nil || rec.Msg != "checkpoint" || rec.Base != "HEAD" || rec.Verdict != "deny" || rec.Cause != "todd-error" || rec.Ms == nil {
		t.Errorf("got %q (%v), want one checkpoint line: HEAD, deny, todd-error, ms", data, err)
	}
}

// A TODD_DEADLINE that is no duration denies every edit, before anything
// runs: without it no check can end in time (#82).
func TestBadDeadlineDenied(t *testing.T) {
	c := runner.ConfigFrom([]string{"TODD_DEADLINE=soon"})

	v := Check(golang.Go{}, c, t.TempDir(), "notes.txt", "")

	_, bad := time.ParseDuration("soon")
	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "TODD_DEADLINE") || !strings.Contains(v.Reason, bad.Error()) {
		t.Errorf("got %+v, want deny todd-error naming TODD_DEADLINE and %q", v, bad)
	}
}

// No language (no manifest marks a project root, #278) denies every edit
// and every checkpoint as todd's own error: nothing can run the tests.
func TestNoLanguageDenied(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})

	for name, v := range map[string]judge.Verdict{
		"check":      Check(nil, runner.LoadConfig(), root, "calc.go", "package calc\n\nvar x = 1\n"),
		"check-tree": CheckTree(nil, runner.LoadConfig(), root, "HEAD"),
	} {
		if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "project root") {
			t.Errorf("%s: got %+v, want deny todd-error naming the project root", name, v)
		}
	}
}
