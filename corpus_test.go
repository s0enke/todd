package todd_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"gopkg.in/yaml.v3"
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

type scenario struct {
	Intent    string
	Languages []string // empty: every language with an adapter
	Steps     []catalogueStep
}

type catalogueStep struct {
	Kind    string // edit; commit and stop come with #8
	Does    string
	Expect  string // allow or deny
	Cause   string
	After   string // test result after the step: result or result/cause
	Says    string // an allow's after when the Q59 blind spot hides a committed failure (#151); default: After
	Pending string // ticket whose rule the step waits for, e.g. "#44"
}

type fixtureFile struct {
	Base  string
	Files map[string]string // added to or overriding the base
	Steps []change
}

// change is one file change; exactly one of Old/New, Append, Write is set.
type change struct {
	File   string
	Old    string
	New    string
	Append string
	Write  string
}

func readYAML(t *testing.T, path string, v any) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// readCatalogue returns the catalogue and its scenario IDs, sorted. YAML
// rejects a duplicate key, so IDs are unique.
func readCatalogue(t *testing.T) (map[string]scenario, []string) {
	t.Helper()
	var catalogue map[string]scenario
	readYAML(t, filepath.Join(corpusDir, "catalogue.yaml"), &catalogue)
	ids := make([]string, 0, len(catalogue))
	for id := range catalogue {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return catalogue, ids
}

// readOptOut returns a language's opt-outs: scenario ID -> reason.
func readOptOut(t *testing.T, language string) map[string]string {
	t.Helper()
	var optOut map[string]string
	readYAML(t, filepath.Join(corpusDir, language, "opt-out.yaml"), &optOut)
	return optOut
}

func fixturePath(language, id string) string {
	return filepath.Join(corpusDir, language, "fixtures", id+".yaml")
}

// appliesTo: a scenario without languages applies to every language.
func (sc scenario) appliesTo(language string) bool {
	return len(sc.Languages) == 0 || slices.Contains(sc.Languages, language)
}

func TestCorpus(t *testing.T) {
	catalogue, ids := readCatalogue(t)
	for _, language := range corpusLanguages {
		optOut := readOptOut(t, language)
		for _, id := range ids {
			if !catalogue[id].appliesTo(language) {
				continue
			}
			t.Run(language+"/"+id, func(t *testing.T) {
				if reason, ok := optOut[id]; ok {
					t.Skip("opted out: " + reason)
				}
				t.Parallel()
				runScenario(t, language, id, catalogue[id])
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
			_, err := os.Stat(fixturePath(language, id))
			hasFixture := err == nil
			switch {
			case !sc.appliesTo(language) && (opted || hasFixture):
				t.Errorf("%s/%s: scenario is limited to %v, remove the fixture or opt-out", language, id, sc.Languages)
			case !sc.appliesTo(language):
			case opted && reason == "":
				t.Errorf("%s/%s: opt-out without a reason", language, id)
			case opted && hasFixture:
				t.Errorf("%s/%s: both a fixture and an opt-out", language, id)
			case !opted && !hasFixture:
				t.Errorf("%s/%s: no fixture and no opt-out", language, id)
			case hasFixture:
				var fx fixtureFile
				readYAML(t, fixturePath(language, id), &fx)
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
			if _, opted := optOut[id]; opted || !sc.appliesTo(language) {
				continue
			}
			for i, step := range sc.Steps {
				if step.Expect != "deny" || step.Pending != "" || !slices.Contains(checkpointCauses, step.Cause) ||
					step.Cause != "over-implemented" && step.After != "green" {
					continue
				}
				t.Run(fmt.Sprintf("%s/%s/step%d", language, id, i+1), func(t *testing.T) {
					t.Parallel()
					dir, fx := scenarioRepo(t, language, id, sc)
					replay(t, dir, sc, fx, i)
					ch := fx.Steps[i]
					write(t, filepath.Join(dir, ch.File), applyChange(t, dir, ch))

					got := check.CheckTree(golang.Go{}, runner.LoadConfig(), dir, "HEAD")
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
			t.Run(fmt.Sprintf("%s/%s/end", language, id), func(t *testing.T) {
				t.Parallel()
				dir, fx := scenarioRepo(t, language, id, sc)
				replay(t, dir, sc, fx, len(sc.Steps))

				got := check.CheckTree(golang.Go{}, runner.LoadConfig(), dir, "HEAD")
				if got.Verdict != "allow" {
					t.Errorf("got %s %q, want allow (reason %q)", got.Verdict, got.Cause, got.Reason)
				}
			})
		}
	}
}

func allowedToGreen(sc scenario) bool {
	for _, step := range sc.Steps {
		if step.Expect != "allow" || step.Pending != "" {
			return false
		}
	}
	return sc.Steps[len(sc.Steps)-1].After == "green"
}

// replay writes the first n steps into dir, following the catalogue's
// verdicts: a denied step does not land.
func replay(t *testing.T, dir string, sc scenario, fx fixtureFile, n int) {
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
func scenarioRepo(t *testing.T, language, id string, sc scenario) (string, fixtureFile) {
	t.Helper()
	var fx fixtureFile
	readYAML(t, fixturePath(language, id), &fx)
	if len(fx.Steps) != len(sc.Steps) {
		t.Fatalf("fixture has %d steps, catalogue %d", len(fx.Steps), len(sc.Steps))
	}
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, language, "base", fx.Base+".yaml"), &base)
	for name, content := range fx.Files {
		base.Files[name] = content
	}
	return gitRepo(t, base.Files), fx
}

func runScenario(t *testing.T, language, id string, sc scenario) {
	dir, fx := scenarioRepo(t, language, id, sc)

	for i, step := range sc.Steps {
		if step.Kind != "edit" {
			t.Fatalf("step %d: kind %q not supported yet (#8)", i+1, step.Kind)
		}
		ch := fx.Steps[i]
		content := applyChange(t, dir, ch)
		before := snapshot(t, dir)

		got := check.Check(golang.Go{}, runner.LoadConfig(), dir, ch.File, content)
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
		measured := resultAfter(t, dir)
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

// applyChange returns the file's content after the change, without writing it.
func applyChange(t *testing.T, dir string, ch change) string {
	t.Helper()
	old, err := os.ReadFile(filepath.Join(dir, ch.File))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	switch {
	case ch.Write != "":
		return ch.Write
	case ch.Append != "":
		return string(old) + ch.Append
	case ch.Old != "":
		if n := strings.Count(string(old), ch.Old); n != 1 {
			t.Fatalf("%s: old text found %d times, want once: %q", ch.File, n, ch.Old)
		}
		return strings.Replace(string(old), ch.Old, ch.New, 1)
	}
	t.Fatalf("%s: change has no old, append or write", ch.File)
	return ""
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
