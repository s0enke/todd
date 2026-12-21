package mutation

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// preparingPassOne is a preparing toy that is also a passOner: its PassOne
// returns helper, the mutator the pass-one sub-path runs instead of the tool's
// own run. It embeds preparing so it keeps the preamble and resolve the
// sub-path relies on.
type preparingPassOne struct {
	preparing
	helper lang.Language
}

func (p preparingPassOne) PassOne([]byte, time.Duration, string, map[string]string, bool) lang.Language {
	return p.helper
}

func (p preparingPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	if run.Tests != nil {
		return p.helper.(interface {
			WithSelection([]string, time.Duration) lang.Language
		}).WithSelection(run.Tests, run.Limit)
	}
	return p.helper
}

func (preparingPassOne) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (preparingPassOne) PassOneFingerprint() string { return "fp" }

// preparingPassOneResolver is a resolving toy that is also a Preparer and a
// passOner: it embeds resolving (its rerun runs reruns[id], so a rerun can make
// a mutant survive), adds a preamble that only writes the pre file, and a
// PassOne returning helper. It is the new test's own fake, embedding resolving
// rather than changing it.
type preparingPassOneResolver struct {
	resolving
	helper lang.Language
	pre    string
}

func (p preparingPassOneResolver) Preamble(argv []string) ([]string, string) {
	return append([]string{"sh", "-c", p.pre}, argv...), "pre"
}

func (preparingPassOneResolver) Times([]byte) (time.Duration, time.Duration, error) {
	return time.Second, time.Second, nil
}

func (p preparingPassOneResolver) PassOne([]byte, time.Duration, string, map[string]string, bool) lang.Language {
	return p.helper
}

func (p preparingPassOneResolver) PassOneFor(run lang.PassOneRun) lang.Language {
	if run.Tests != nil {
		return p.helper.(interface {
			WithSelection([]string, time.Duration) lang.Language
		}).WithSelection(run.Tests, run.Limit)
	}
	return p.helper
}

func (preparingPassOneResolver) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (preparingPassOneResolver) PassOneFingerprint() string { return "fp" }

// Mutation names the report file resolving.Rerun writes to ("report"), so the
// sub-path's rerun of the helper's errored mutant reads the file the rerun
// produced rather than the embedded toy's own report name.
func (preparingPassOneResolver) Mutation(string, []string) ([]string, string) {
	return []string{"true"}, "report"
}

// testsRunning is a TestsMutator toy whose mutation run writes a fixed report.
// It is a different type from the passOner language, so the type gate keeps a
// TestsRunning mutator on the wrapper.
type testsRunning struct {
	lang.Language
	script string
}

func (r testsRunning) TestsMutation(string, []string, []string, time.Duration) ([]string, string) {
	return []string{"sh", "-c", r.script}, "report"
}

// fingerprintingPassOne is a passOner that also fingerprints its embedded
// helper source (#1099): PassOneFingerprint goes into the sub-path's store key,
// so a report an older helper wrote is not reused. Its own fake, embedding
// preparingPassOne.
type fingerprintingPassOne struct {
	preparingPassOne
	fp string
}

func (p fingerprintingPassOne) PassOneFingerprint() string { return p.fp }

// selectingRun is a resolveRun that also takes a selection (#1102): WithSelection
// rewrites its script to report an id built from the tests and the limit, so a
// run shows the selection reached the helper. Its own fake, embedding resolveRun.
type selectingRun struct {
	resolveRun
}

func (r selectingRun) WithSelection(tests []string, limit time.Duration) lang.Language {
	r.script = "printf 'e " + strings.Join(tests, "+") + "-" + limit.String() + "\\n' > report"
	return r
}

// List only enumerates mutants and runs no preamble, so even with PassOne on
// and the language a passOner it lists through the wrapper (#1090): the sub-path
// needs the preamble's baseline, which List does not run. The helper here would
// error if the sub-path ran it.
func TestListPassOneLists(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := List(toddignore.VCS, l, c, root, nil, ".", nil); problem != "" {
		t.Errorf("List problem %q; want none — List lists through the wrapper, not the helper", problem)
	}
}

// statsReporting is a passOner that reports its helper's per-package stats
// (#1092, #1118), so the sub-path has counts to log. It embeds preparingPassOne
// for the rest.
type statsReporting struct {
	preparingPassOne
	stats lang.PassOneStats
}

func (s statsReporting) PassOneStats([]byte) lang.PassOneStats { return s.stats }

// metricsNamed are the metrics lines of the file at path whose msg is the
// given one.
func metricsNamed(t *testing.T, path, msg string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if err := d.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}
