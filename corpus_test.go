package todd_test

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	gitvcs "github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/start"
)

// gitAdapter answers the VCS port in these tests: they run the real git.
// The import has a name of its own, as git is this package's helper.
var gitAdapter = gitvcs.Adapter{}

// The scenario corpus (#48): a language-neutral catalogue of scenarios under
// testdata/corpus, and per language a fixture with the concrete files. At
// root, each scenario runs on toy in its own temp git repo; every step is
// judged by the check itself, in-process (#174). The test result after
// each step, and each real language's fixtures, are the contract rows' job
// (internal/lang/langtest, #791).

const corpusDir = "testdata/corpus"

// corpusLanguages are the real languages whose corpus files
// TestCorpusIntegrity checks: their contract rows read them.
var corpusLanguages = []string{"go"}

// toyScenarios run at root on toy, from their toy fixtures (Q100): their
// verdicts, causes and checkpoint cases. The test result after each step
// is the contract rows' job (internal/lang/langtest). The rest run at root
// no more (#791): their real adapter's contract rows, and the core pins
// their split comments name. A toy fixture without a catalogue scenario
// fails t (#933).
func toyScenarios(t *testing.T) []string {
	t.Helper()
	ids, err := corpus.ScenarioFixtures(corpusDir, "toy")
	if err != nil {
		t.Fatal(err)
	}
	return ids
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

// readScenario is corpus.Read of the corpus dir that fails t. A scenario's
// subtest calls it itself, so that it depends on its own scenario's file
// and on no other's (#1527).
func readScenario(t *testing.T, id string) corpus.Scenario {
	t.Helper()
	sc, err := corpus.Read(corpusDir, id)
	if err != nil {
		t.Fatal(err)
	}
	return sc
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
	for _, id := range toyScenarios(t) {
		t.Run("toy/"+id, func(t *testing.T) {
			t.Parallel()
			runScenario(t, toy.Toy{}, "toy", id, readScenario(t, id))
		})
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

// A deny step with one of corpus.CheckpointCauses (#276), written as a
// dirty tree on HEAD, gets the same deny from check.CheckTree, or the
// step's checkpoint cause: the checkpoint judges against HEAD and has no
// last green, so a rule about the last green gives another cause there
// (#1575). Untested-change: a production change with no test file changed
// since the base is a refactor (Q75). A step that leaves the tree red is
// skipped: there a checkpoint denies the red itself, unless the step is
// the over-implemented one that turns it green. A commit step gets no
// verdict, so none is judged; the replay commits as the step does, and
// later steps are judged against the HEAD it made (#1640). An allowed step
// with a checkpoint cause is replayed too: the checkpoint denies its tree
// (#1700). The scenario's own subtest reads it, so its cases depend on no
// other scenario's file (#1527).
func TestCheckpointCorpus(t *testing.T) {
	l := toy.Toy{}
	for _, id := range toyScenarios(t) {
		t.Run("toy/"+id, func(t *testing.T) {
			t.Parallel()
			sc := readScenario(t, id)
			for i, step := range sc.Steps {
				if !step.Replayed() {
					continue
				}
				want := step.Cause
				if step.Checkpoint != "" {
					want = step.Checkpoint
				}
				t.Run(fmt.Sprintf("step%d", i+1), func(t *testing.T) {
					t.Parallel()
					dir, fx := scenarioRepo(t, "toy", id, sc)
					replay(t, dir, sc, fx, i)
					land(t, dir, fx.Steps[i])

					got := check.CheckTree(runwire.Broker, runwire.Kept, gitAdapter, l, runner.LoadConfig(), dir, "HEAD")
					if got.Verdict != "deny" || got.Cause != want {
						t.Errorf("got %s %q, want deny %q (reason %q)", got.Verdict, got.Cause, want, got.Reason)
					}
				})
			}
			// A scenario that ends green with every step allowed is honest
			// work: as one dirty tree on its base, the checkpoint allows it. A
			// commit step is not allowed, so a scenario with one has no such
			// case: its end is no dirty tree on its base.
			if !allowedToGreen(sc) {
				return
			}
			t.Run("end", func(t *testing.T) {
				t.Parallel()
				dir, fx := scenarioRepo(t, "toy", id, sc)
				replay(t, dir, sc, fx, len(sc.Steps))

				got := check.CheckTree(runwire.Broker, runwire.Kept, gitAdapter, l, runner.LoadConfig(), dir, "HEAD")
				if got.Verdict != "allow" {
					t.Errorf("got %s %q, want allow (reason %q)", got.Verdict, got.Cause, got.Reason)
				}
			})
		})
	}
}

// allowedToGreen says whether the edit check and the checkpoint allow each
// judged step of sc, and it ends green. No check judges an outside step, so
// only the checkpoint at the end judges its change (#1922).
func allowedToGreen(sc corpus.Scenario) bool {
	return !slices.ContainsFunc(sc.Steps, func(step corpus.Step) bool {
		return !step.Lands() || step.Pending != "" || step.Checkpoint != ""
	}) && sc.Steps[len(sc.Steps)-1].After == "green"
}

// replay writes the first n steps into dir, following the catalogue's
// verdicts: a denied step does not land, a commit step commits.
func replay(t *testing.T, dir string, sc corpus.Scenario, fx corpus.Fixture, n int) {
	t.Helper()
	for j := range n {
		if sc.Steps[j].Kind == "commit" {
			commit(t, dir)
			continue
		}
		if sc.Steps[j].Lands() {
			landEach(t, dir, fx.Steps[j])
		}
	}
}

// landEach puts each file of a step into dir: ch and each More.
func landEach(t *testing.T, dir string, ch corpus.Change) {
	t.Helper()
	for c := &ch; c != nil; c = c.More {
		land(t, dir, *c)
	}
}

// land puts one change into dir: a removal removes its file (#1684,
// roborev 2677), any other change writes what corpus.Apply makes.
func land(t *testing.T, dir string, ch corpus.Change) {
	t.Helper()
	if ch.Remove {
		if err := os.Remove(filepath.Join(dir, ch.File)); err != nil {
			t.Fatal(err)
		}
		return
	}
	write(t, filepath.Join(dir, ch.File), applyChange(t, dir, ch))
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
	t.Helper()
	playScenario(t, runner.LoadConfig(), l, language, id, sc)
}

// playScenario is runScenario with the config of the check of each edit step.
func playScenario(t *testing.T, checked runner.Config, l lang.Language, language, id string, sc corpus.Scenario) {
	dir, fx := scenarioRepo(t, language, id, sc)
	recordStart(t, l, language, dir, fx, sc.Record)

	for i, step := range sc.Steps {
		if step.Kind == "bash" {
			bashStep(t, l, dir, i+1, step, fx.Steps[i])
			continue
		}
		if step.Kind == "commit" {
			commit(t, dir)
			continue
		}
		if step.Kind == "outside" {
			landEach(t, dir, fx.Steps[i])
			continue
		}
		if step.Kind != "edit" {
			t.Fatalf("step %d: kind %q not supported yet (#8)", i+1, step.Kind)
		}
		ch := fx.Steps[i]
		content := applyChange(t, dir, ch)
		before := snapshot(t, dir)

		got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, l, checked, dir, ch.File, content)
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
		// checked even when this one is pending. The seen tree follows it
		// too: a step that todd denied would make a start otherwise (#1700).
		if step.Lands() {
			if got.Verdict != "allow" {
				c := runner.LoadConfig()
				c.Read = base.DiskFiles(gitAdapter, l, dir)
				start.After(gitAdapter, l, c, dir, ch.File, content, true)
			}
			write(t, filepath.Join(dir, ch.File), content)
		}
		// The test result after the step is the contract rows' job (Q100),
		// and todd result knows no toy project (#770), so the catalogue's
		// after stands. An allow tells the agent where the tree is now
		// (#173).
		says := step.After
		if step.Says != "" {
			says = step.Says
		}
		if says == "none" { // an allow that ran nothing names no after (#1410)
			says = ""
		}
		if matches && got.Verdict == "allow" && got.After != says {
			t.Errorf("step %d (%s): allow says after %q, want %q", i+1, step.Does, got.After, says)
		}
	}
}

// bashStep makes step n's file changes, ch and each More, as one Bash call
// in dir and judges it as the hook does (check.JudgeBash, #1545): kept is
// an allow, put back a deny, with the judged verdict's cause. The step's
// files end as the catalogue's verdict leaves them.
func bashStep(t *testing.T, l lang.Language, dir string, n int, step corpus.Step, ch corpus.Change) {
	t.Helper()
	s := gitvcs.Store{Root: dir, Dir: t.TempDir()}
	if err := s.Snapshot("step"); err != nil {
		t.Fatal(err)
	}
	was, made, removed := map[string]*string{}, map[string]string{}, map[string]bool{}
	for c := &ch; c != nil; c = c.More {
		if _, ok := was[c.File]; !ok {
			was[c.File] = nil
			if b, err := os.ReadFile(filepath.Join(dir, c.File)); err == nil {
				old := string(b)
				was[c.File] = &old
			}
		}
		if c.Remove { // #1684
			made[c.File], removed[c.File] = "", true
			if err := os.Remove(filepath.Join(dir, c.File)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		made[c.File] = applyChange(t, dir, *c)
		write(t, filepath.Join(dir, c.File), made[c.File])
	}

	got := check.JudgeBash(runwire.Broker, runwire.Kept, gitAdapter, l, runner.LoadConfig(), s.Root, s, "step")
	verdict := "allow"
	if got.Reason != "" {
		verdict = "deny"
	}
	matches := verdict == step.Expect && got.Verdict.Cause == step.Cause
	switch {
	case step.Pending != "" && matches:
		t.Errorf("step %d (%s): matches now, remove pending %s", n, step.Does, step.Pending)
	case step.Pending == "" && !matches:
		t.Errorf("step %d (%s): got %s %q on route %q, want %s %q (put back %q, reason %q)",
			n, step.Does, verdict, got.Verdict.Cause, got.Route, step.Expect, step.Cause, got.Reason, got.Verdict.Reason)
	}
	says := step.After
	if step.Says != "" {
		says = step.Says
	}
	if says == "none" {
		says = ""
	}
	if matches && verdict == "allow" && got.Route == "write" && got.Verdict.After != says {
		t.Errorf("step %d (%s): allow says after %q, want %q", n, step.Does, got.Verdict.After, says)
	}

	for file, content := range made {
		path := filepath.Join(dir, file)
		now, err := os.ReadFile(path)
		want, gone := content, removed[file]
		if verdict == "deny" {
			want, gone = "", was[file] == nil
			if !gone {
				want = *was[file]
			}
		}
		if (err != nil) != gone || string(now) != want {
			t.Errorf("step %d (%s): %s not as JudgeBash's %s leaves it", n, step.Does, file, verdict)
		}
		// The tree follows the catalogue's verdict, so later steps stay
		// checked even when this one is pending.
		switch keep := was[file]; {
		case step.Lands() && removed[file]:
			_ = os.Remove(path)
		case step.Lands():
			write(t, path, content)
		case keep != nil:
			write(t, path, *keep)
		default:
			_ = os.Remove(path)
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

// commit is a commit step (#1640): git commit -am in dir, which moves
// HEAD and gets no verdict.
func commit(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-am", "step")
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
