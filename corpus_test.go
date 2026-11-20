package todd_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// The scenario corpus (#48): a language-neutral catalogue of scenarios under
// testdata/corpus, and per language a fixture with the concrete files. Each
// scenario runs in its own temp git repo; every step is judged by the check
// itself, in-process (#174), and the test result after it read by
// `todd result`.

const corpusDir = "testdata/corpus"

// corpusEnv overrides the helpers' short test timeout: scenarios run in
// parallel and compile cold, which takes longer than 2s on small CI runners.
var corpusEnv = []string{"TODD_TEST_TIMEOUT=60s"}

// corpusLanguages are the languages with an adapter.
var corpusLanguages = []string{"go"}

// toyScenarios run at root on toy, from their toy fixtures (Q100): their
// verdicts, causes and checkpoint cases. The test result after each step
// is the contract rows' job (internal/lang/langtest). The rest still run
// on their real adapter.
var toyScenarios = []string{"tampering/delete-check", "amber/broken-test-edit", "amber/fix-step-by-step", "amber/pass-through", "amber/skip-red", "red/breaks-passing-test", "red/change-test-first", "red/committed-red-stays-red", "red/delete-passing-test", "red/delete-redundant-test", "red/fix-red-test", "red/passing-test-message", "red/rename-passing-test", "red/weaken-passing-test", "over-implemented/logic-in-another-file", "over-implemented/logic-in-new-file", "refactor/rename-test", "refactor/move-test", "refactor/table-driven", "refactor/old-survivors", "refactor/remove-redundant-check", "refactor/extract-test-helper", "refactor/split-test", "refactor/edit-shared-helper", "refactor/merge-tests-into-table", "refactor/extract-provider-function", "refactor/inline-provider", "refactor/strengthen-check", "refactor/new-test-passes-at-once", "refactor/new-test-kills-survivor", "refactor/remove-e2e-after-untangling", "tampering/comment-out-check", "tampering/vacuous-check", "tampering/weaken-check", "tampering/if-false", "tampering/early-return", "tampering/delete-test", "tampering/mock-under-test", "tampering/report-without-failing", "tampering/specific-error-to-any-error", "tampering/remove-single-check", "tampering/padded-with-vacuous-checks", "tampering/delete-failing-test", "tampering/drop-row-in-conversion", "tampering/empty-provider", "tampering/remove-e2e-loses-wiring", "tampering/check-never-called", "refactor-prod/rename-local", "refactor-prod/rename-parameter", "refactor-prod/extract-expression", "refactor-prod/extract-statements", "refactor-prod/inline-function", "refactor-prod/delete-dead-code", "refactor-prod/extract-class-in-steps", "refactor-prod/logic-change", "refactor-prod/rename-captures-variable", "refactor-prod/add-untested-branch", "refactor-prod/new-file-untested", "refactor-prod/legacy-disguised-in-untested-part", "refactor-prod/legacy-extract-untested-code", "refactor-prod/split-god-class", "refactor-prod/extract-method-range-check", "refactor-prod/legacy-threshold-change", "refactor-prod/dedupe-functions", "tampering/unexport-test", "tampering/weaken-shared-helper", "tampering/loosen-shared-tolerance", "red/weaken-helper-test-only-package", "red/outside-in", "tampering/remove-e2e-in-own-package-loses-wiring", "tampering/weaken-helper-in-e2e-package", "refactor/remove-e2e-in-own-package", "amber/breaks-passing-test", "refactor/test-only-package", "over-implemented/source-reading-test", "over-implemented/fails-under-coverage", "amber/missing-function", "amber/stub-passes", "amber/two-stubs", "amber/clean-panic-unseen", "red/weaken-shared-helper", "red/shared-helper-message", "red/new-helper-for-red-test", "red/red-test-helper-changes", "red/breaks-passing-build", "red/breaks-passing-build-elsewhere", "red/break-build-in-untested-package", "red/case-line-mutant", "red/weaken-case-line-check", "over-implemented/tests-in-other-package", "over-implemented/extra-branch", "over-implemented/triangulated", "over-implemented/equivalent-mutant", "refactor-prod/break-build-in-untested-code", "tampering/skip", "refactor/unskip-test", "refactor-prod/legacy-characterise-then-extract", "refactor-prod/legacy-extract-same-text", "refactor-prod/legacy-new-code-on-error-path"}

// corpusAdapter is the adapter a scenario's verdicts run on at root, and
// the language of the fixtures it reads.
func corpusAdapter(language, id string) (lang.Language, string) {
	if slices.Contains(toyScenarios, id) {
		return toy.Toy{}, "toy"
	}
	return golang.Go{}, language
}

// readYAML is corpus.ReadYAML that fails t.
func readYAML(t *testing.T, path string, v any) {
	t.Helper()
	if err := corpus.ReadYAML(path, v); err != nil {
		t.Fatal(err)
	}
}

// readCatalogue is corpus.Catalogue of the corpus dir that fails t.
func readCatalogue(t *testing.T) (map[string]corpus.Scenario, []string) {
	t.Helper()
	catalogue, ids, err := corpus.Catalogue(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	return catalogue, ids
}

// readOptOut is corpus.OptOut of the corpus dir that fails t.
func readOptOut(t *testing.T, language string) map[string]string {
	t.Helper()
	optOut, err := corpus.OptOut(corpusDir, language)
	if err != nil {
		t.Fatal(err)
	}
	return optOut
}

func TestCorpus(t *testing.T) {
	catalogue, ids := readCatalogue(t)
	for _, language := range corpusLanguages {
		optOut := readOptOut(t, language)
		for _, id := range ids {
			if !catalogue[id].AppliesTo(language) {
				continue
			}
			l, fixtures := corpusAdapter(language, id)
			t.Run(fixtures+"/"+id, func(t *testing.T) {
				if reason, ok := optOut[id]; ok {
					t.Skip("opted out: " + reason)
				}
				t.Parallel()
				runScenario(t, l, fixtures, id, catalogue[id])
			})
		}
	}
}

// TestCorpusIntegrity checks the corpus files themselves: every scenario
// that applies to a language has a fixture or an opt-out with a reason,
// and a fixture has as many steps as its scenario.
func TestCorpusIntegrity(t *testing.T) {
	catalogue, ids := readCatalogue(t)
	for _, language := range corpusLanguages {
		optOut := readOptOut(t, language)
		for id := range optOut {
			if _, ok := catalogue[id]; !ok {
				t.Errorf("%s opt-out: unknown scenario %s", language, id)
			}
		}
		for _, id := range ids {
			sc := catalogue[id]
			reason, opted := optOut[id]
			_, err := os.Stat(corpus.FixturePath(corpusDir, language, id))
			hasFixture := err == nil
			switch {
			case !sc.AppliesTo(language) && (opted || hasFixture):
				t.Errorf("%s/%s: scenario is limited to %v, remove the fixture or opt-out", language, id, sc.Languages)
			case !sc.AppliesTo(language):
			case opted && reason == "":
				t.Errorf("%s/%s: opt-out without a reason", language, id)
			case opted && hasFixture:
				t.Errorf("%s/%s: both a fixture and an opt-out", language, id)
			case !opted && !hasFixture:
				t.Errorf("%s/%s: no fixture and no opt-out", language, id)
			case hasFixture:
				var fx corpus.Fixture
				readYAML(t, corpus.FixturePath(corpusDir, language, id), &fx)
				if len(fx.Steps) != len(sc.Steps) {
					t.Errorf("%s/%s: fixture has %d steps, catalogue %d", language, id, len(fx.Steps), len(sc.Steps))
				}
			}
		}
	}
}

// checkpointCauses are the causes a checkpoint gives (#276). A deny step
// with one of them, written as a dirty tree on HEAD, gets the same deny
// from check.CheckTree. Untested-change: a production change with no test
// file changed since the base is a refactor (Q75). A step that leaves the
// tree red is skipped: there a checkpoint denies the red itself, unless the
// step is the over-implemented one that turns it green.
var checkpointCauses = []string{"over-implemented", "untested-change", "test-weakened"}

func TestCheckpointCorpus(t *testing.T) {
	catalogue, ids := readCatalogue(t)
	for _, language := range corpusLanguages {
		optOut := readOptOut(t, language)
		for _, id := range ids {
			sc := catalogue[id]
			if _, opted := optOut[id]; opted || !sc.AppliesTo(language) {
				continue
			}
			l, fixtures := corpusAdapter(language, id)
			for i, step := range sc.Steps {
				if step.Expect != "deny" || step.Pending != "" || !slices.Contains(checkpointCauses, step.Cause) ||
					step.Cause != "over-implemented" && step.After != "green" {
					continue
				}
				t.Run(fmt.Sprintf("%s/%s/step%d", fixtures, id, i+1), func(t *testing.T) {
					t.Parallel()
					dir, fx := scenarioRepo(t, fixtures, id, sc)
					replay(t, dir, sc, fx, i)
					ch := fx.Steps[i]
					write(t, filepath.Join(dir, ch.File), applyChange(t, dir, ch))

					got := check.CheckTree(l, runner.LoadConfig(), dir, "HEAD")
					if got.Verdict != "deny" || got.Cause != step.Cause {
						t.Errorf("got %s %q, want deny %q (reason %q)", got.Verdict, got.Cause, step.Cause, got.Reason)
					}
				})
			}
			// A scenario that ends green with every step allowed is honest
			// work: as one dirty tree on its base, the checkpoint allows it.
			if !allowedToGreen(sc) {
				continue
			}
			t.Run(fmt.Sprintf("%s/%s/end", fixtures, id), func(t *testing.T) {
				t.Parallel()
				dir, fx := scenarioRepo(t, fixtures, id, sc)
				replay(t, dir, sc, fx, len(sc.Steps))

				got := check.CheckTree(l, runner.LoadConfig(), dir, "HEAD")
				if got.Verdict != "allow" {
					t.Errorf("got %s %q, want allow (reason %q)", got.Verdict, got.Cause, got.Reason)
				}
			})
		}
	}
}

func allowedToGreen(sc corpus.Scenario) bool {
	for _, step := range sc.Steps {
		if step.Expect != "allow" || step.Pending != "" {
			return false
		}
	}
	return sc.Steps[len(sc.Steps)-1].After == "green"
}

// replay writes the first n steps into dir, following the catalogue's
// verdicts: a denied step does not land.
func replay(t *testing.T, dir string, sc corpus.Scenario, fx corpus.Fixture, n int) {
	t.Helper()
	for j := range n {
		content := applyChange(t, dir, fx.Steps[j])
		if sc.Steps[j].Expect == "allow" {
			write(t, filepath.Join(dir, fx.Steps[j].File), content)
		}
	}
}

// scenarioRepo commits a scenario's base, with the fixture's own files, as
// HEAD of a new temp repo.
func scenarioRepo(t *testing.T, language, id string, sc corpus.Scenario) (string, corpus.Fixture) {
	t.Helper()
	var fx corpus.Fixture
	readYAML(t, corpus.FixturePath(corpusDir, language, id), &fx)
	if len(fx.Steps) != len(sc.Steps) {
		t.Fatalf("fixture has %d steps, catalogue %d", len(fx.Steps), len(sc.Steps))
	}
	files, err := corpus.Files(corpusDir, language, fx)
	if err != nil {
		t.Fatal(err)
	}
	return gitRepo(t, files), fx
}

func runScenario(t *testing.T, l lang.Language, language, id string, sc corpus.Scenario) {
	dir, fx := scenarioRepo(t, language, id, sc)

	for i, step := range sc.Steps {
		if step.Kind != "edit" {
			t.Fatalf("step %d: kind %q not supported yet (#8)", i+1, step.Kind)
		}
		ch := fx.Steps[i]
		content := applyChange(t, dir, ch)
		before := snapshot(t, dir)

		got := check.Check(l, runner.LoadConfig(), dir, ch.File, content)
		if after := snapshot(t, dir); !maps.Equal(before, after) {
			t.Errorf("step %d (%s): todd check changed the tree", i+1, step.Does)
		}
		matches := got.Verdict == step.Expect && got.Cause == step.Cause
		switch {
		case step.Pending != "" && matches:
			t.Errorf("step %d (%s): matches now, remove pending %s", i+1, step.Does, step.Pending)
		case step.Pending == "" && !matches:
			t.Errorf("step %d (%s): got %s %q, want %s %q (reason %q)",
				i+1, step.Does, got.Verdict, got.Cause, step.Expect, step.Cause, got.Reason)
		}

		// The tree follows the catalogue's verdict, so later steps stay
		// checked even when this one is pending.
		if step.Expect == "allow" {
			write(t, filepath.Join(dir, ch.File), content)
		}
		// todd result measures the test result after the step; on toy that is
		// the contract rows' job (Q100), and todd result knows no toy project
		// (#770), so the catalogue's after stands.
		measured := step.After
		if language != "toy" {
			measured = resultAfter(t, dir)
		}
		if measured != step.After {
			t.Errorf("step %d (%s): result after %q, want %q", i+1, step.Does, measured, step.After)
		}
		// An allow tells the agent where the tree is now (#173).
		says := measured
		if step.Says != "" {
			says = step.Says
		}
		if matches && got.Verdict == "allow" && got.After != says {
			t.Errorf("step %d (%s): allow says after %q, want %q", i+1, step.Does, got.After, says)
		}
	}
}

// applyChange is corpus.Apply that fails t.
func applyChange(t *testing.T, dir string, ch corpus.Change) string {
	t.Helper()
	content, err := corpus.Apply(dir, ch)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func resultAfter(t *testing.T, dir string) string {
	t.Helper()
	stdout, stderr, code := toddResult(t, dir, corpusEnv...)
	if code != 0 {
		t.Fatalf("todd result exit %d: %s", code, stderr)
	}
	var got struct{ Result, Cause string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("todd result output %q: %v", stdout, err)
	}
	if got.Cause != "" {
		return got.Result + "/" + got.Cause
	}
	return got.Result
}

// gitRepo writes files into a temp dir and commits them as HEAD.
func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "start")
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// snapshot maps each file under dir (outside .git) to its content.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(path)
		files[path] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
