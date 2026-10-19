package todd_test

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The scenario corpus (#48): a language-neutral catalogue of scenarios under
// testdata/corpus, and per language a fixture with the concrete files. Each
// scenario runs in its own temp git repo; every step is judged by
// `todd check` and the test result after it read by `todd result`.

const corpusDir = "testdata/corpus"

// corpusLanguages are the languages with an adapter.
var corpusLanguages = []string{"go"}

type scenario struct {
	Intent string
	Steps  []catalogueStep
}

type catalogueStep struct {
	Kind    string // edit; commit and stop come with #8
	Does    string
	Expect  string // allow or deny
	Cause   string
	After   string // test result after the step: result or result/cause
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

func TestCorpus(t *testing.T) {
	var catalogue map[string]scenario
	readYAML(t, filepath.Join(corpusDir, "catalogue.yaml"), &catalogue)
	ids := make([]string, 0, len(catalogue))
	for id := range catalogue {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, language := range corpusLanguages {
		for _, id := range ids {
			t.Run(language+"/"+id, func(t *testing.T) {
				t.Parallel()
				runScenario(t, language, id, catalogue[id])
			})
		}
	}
}

func runScenario(t *testing.T, language, id string, sc scenario) {
	var fx fixtureFile
	readYAML(t, filepath.Join(corpusDir, language, "fixtures", id+".yaml"), &fx)
	if len(fx.Steps) != len(sc.Steps) {
		t.Fatalf("fixture has %d steps, catalogue %d", len(fx.Steps), len(sc.Steps))
	}
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, language, "base", fx.Base+".yaml"), &base)
	for name, content := range fx.Files {
		base.Files[name] = content
	}
	dir := gitRepo(t, base.Files)

	for i, step := range sc.Steps {
		if step.Kind != "edit" {
			t.Fatalf("step %d: kind %q not supported yet (#8)", i+1, step.Kind)
		}
		ch := fx.Steps[i]
		content := applyChange(t, dir, ch)
		before := snapshot(t, dir)

		stdout, code := todd(t, dir, content, nil, "check", dir, ch.File)
		if code != 0 {
			t.Fatalf("step %d: todd check exit %d: %q", i+1, code, stdout)
		}
		var got struct{ Verdict, Cause, Reason string }
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("step %d: todd check output %q: %v", i+1, stdout, err)
		}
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
		if got := resultAfter(t, dir); got != step.After {
			t.Errorf("step %d (%s): result after %q, want %q", i+1, step.Does, got, step.After)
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
	stdout, stderr, code := toddResult(t, dir)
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
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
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
