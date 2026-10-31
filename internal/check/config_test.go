package check

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/golang"
)

// ConfigFrom reads the config from KEY=VALUE pairs instead of the process
// env (#174): in-process checks in parallel each get their own.
func TestConfigFrom(t *testing.T) {
	c := ConfigFrom([]string{"TODD_TEST_TIMEOUT=7s", "TODD_MUTATION_TIMEOUT=3s", "TODD_EXEC=env X=1", "TODD_DEADLINE=8s"})
	if c.testTimeout != "7s" || c.mutationTimeout != "3s" || c.execPrefix != "env X=1" || c.deadline != "8s" {
		t.Errorf("got %+v", c)
	}
	// 9m: below the plugin's 600 s hook timeout (TestProjectHooksMatchPluginHooks).
	if d := ConfigFrom(nil); d.testTimeout != "5m" || d.mutationTimeout != "4m" || d.execPrefix != "" || d.deadline != "9m" {
		t.Errorf("defaults: got %+v", d)
	}
}

// Other pairs go to every tool run, e.g. a marker file a fixture's test
// writes.
func TestConfigFromPassesOtherEnvToTools(t *testing.T) {
	c := ConfigFrom([]string{"MARK=hello"})

	out, _, _, err := runWithin(c, t.TempDir(), 10*time.Second, []string{"sh", "-c", "echo $MARK"})

	if err != nil || string(out) != "hello\n" {
		t.Errorf("got %q, %v, want \"hello\\n\"", out, err)
	}
}

// A mutant's tests get at most the time left for the whole mutation run,
// so a hanging mutant never outlasts it (#82).
func TestPerMutantTimeoutWithinMutationRun(t *testing.T) {
	for name, row := range map[string]struct{ deadline, most time.Duration }{
		"TODD_MUTATION_TIMEOUT": {0, 2 * time.Second},
		"the check's deadline":  {time.Second, time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			var got time.Duration
			l := recordMutation{timeout: &got}
			c := ConfigFrom([]string{"TODD_MUTATION_TIMEOUT=2s"})
			if row.deadline > 0 {
				c.until = time.Now().Add(row.deadline)
			}

			mutantSet(l, c, l.ParseMutation, t.TempDir(), ".", nil, time.Minute, nil)

			if got > row.most {
				t.Errorf("per-mutant timeout %v, want at most %v", got, row.most)
			}
		})
	}
}

// recordMutation is Go, but its mutation run only records the per-mutant
// timeout.
type recordMutation struct {
	golang.Go
	timeout *time.Duration
}

func (r recordMutation) Mutation(dir string, timeout time.Duration, funcs []string) ([]string, string) {
	*r.timeout = timeout
	return []string{"true"}, "report.json"
}

// A TODD_DEADLINE that is no duration denies every edit, before anything
// runs: without it no check can end in time (#82).
func TestBadDeadlineDenied(t *testing.T) {
	c := ConfigFrom([]string{"TODD_DEADLINE=soon"})

	v := Check(golang.Go{}, c, t.TempDir(), "notes.txt", "")

	_, bad := time.ParseDuration("soon")
	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "TODD_DEADLINE") || !strings.Contains(v.Reason, bad.Error()) {
		t.Errorf("got %+v, want deny todd-error naming TODD_DEADLINE and %q", v, bad)
	}
}

// No language (no manifest marks a project root, #278) denies every edit
// and every checkpoint as todd's own error: nothing can run the tests.
func TestNoLanguageDenied(t *testing.T) {
	root := committed(t, map[string]string{"calc.go": "package calc\n"})

	for name, v := range map[string]judge.Verdict{
		"check":      Check(nil, LoadConfig(), root, "calc.go", "package calc\n\nvar x = 1\n"),
		"check-tree": CheckTree(nil, LoadConfig(), root, "HEAD"),
	} {
		if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "project root") {
			t.Errorf("%s: got %+v, want deny todd-error naming the project root", name, v)
		}
	}
}
