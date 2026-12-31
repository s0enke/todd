package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A check appends one line with its verdict, its cause and how long it took
// (#75), also when it ends early.
func TestCheckAppendsMetricsLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.ConfigFrom([]string{"TODD_METRICS=" + path})

	Check(runwire.Broker, runwire.Kept, git.Adapter{}, nil, c, t.TempDir(), "calc.go", "")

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

	Check(runwire.Broker, runwire.Kept, git.Adapter{}, nil, runner.ConfigFrom(nil).LogTo(path), t.TempDir(), "calc.go", "")

	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"msg":"check","file":"calc.go","verdict":"deny","cause":"todd-error"`) {
		t.Errorf("got log %q, want the check line", data)
	}
}

// A checkpoint appends one line too, with its base instead of a file.
func TestCheckTreeAppendsMetricsLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.ConfigFrom([]string{"TODD_METRICS=" + path})

	CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, nil, c, t.TempDir(), "HEAD")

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

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, t.TempDir(), "notes.txt", "")

	_, bad := time.ParseDuration("soon")
	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "TODD_DEADLINE") || !strings.Contains(v.Reason, bad.Error()) {
		t.Errorf("got %+v, want deny todd-error naming TODD_DEADLINE and %q", v, bad)
	}
}

// A TODD_TEST_TIMEOUT or TODD_MUTATION_TIMEOUT that is no duration denies
// every edit at the check's start, as a bad TODD_DEADLINE does (#523).
func TestBadTimeoutsDenied(t *testing.T) {
	for _, name := range []string{"TODD_TEST_TIMEOUT", "TODD_MUTATION_TIMEOUT"} {
		c := runner.ConfigFrom([]string{name + "=soon"})

		v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, t.TempDir(), "notes.txt", "")

		_, bad := time.ParseDuration("soon")
		if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, name) || !strings.Contains(v.Reason, bad.Error()) {
			t.Errorf("%s: got %+v, want deny todd-error naming it and %q", name, v, bad)
		}
	}
}

// A checkpoint denies a time setting that is no duration at its start too,
// as an edit does, instead of running with the default (#523).
func TestBadTimeSettingDeniesCheckpoint(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": "package calc\n"})

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=soon"}), root, "HEAD")

	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "TODD_TEST_TIMEOUT") {
		t.Errorf("got %+v, want deny todd-error naming TODD_TEST_TIMEOUT", v)
	}
}

// No language (no manifest marks a project root, #278) denies every edit
// and every checkpoint as todd's own error: nothing can run the tests.
func TestNoLanguageDenied(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})

	for name, v := range map[string]judge.Verdict{
		"check":      Check(runwire.Broker, runwire.Kept, git.Adapter{}, nil, runner.LoadConfig(), root, "calc.go", "package calc\n\nvar x = 1\n"),
		"check-tree": CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, nil, runner.LoadConfig(), root, "HEAD"),
	} {
		if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "project root") {
			t.Errorf("%s: got %+v, want deny todd-error naming the project root", name, v)
		}
	}
}
