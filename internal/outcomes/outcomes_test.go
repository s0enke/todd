package outcomes_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// write puts content at name under dir.
func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// project is a temp project root with calc.go and its test, and a .git
// folder.
func project(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "calc.go", "package calc\n")
	write(t, root, "calc_test.go", "package calc\n")
	write(t, root, ".git/HEAD", "ref: refs/heads/main\n")
	return root
}

// scan is outcomes.Scan of root; it fails the test on an error.
func scan(t *testing.T, root string) outcomes.Tree {
	t.Helper()
	tree, err := outcomes.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// A tree Scan can't read is an error, so the run goes uncached: a missing
// root, a file it can't read (here a link to nothing).
func TestScanUnreadable(t *testing.T) {
	if _, err := outcomes.Scan(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("missing root: want an error")
	}
	root := project(t)
	if err := os.Symlink("nowhere.go", filepath.Join(root, "link.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := outcomes.Scan(root); err == nil {
		t.Error("a link to nothing: want an error")
	}
}

func goTestArgv(limit func([]lang.Unit) time.Duration) []string {
	return []string{"go", "test", "-timeout", limit(nil).String(), "-run", "^TestAdd$", "./..."}
}

var goTest = outcomes.Of(goTestArgv)

// A run's key is the same for the same run and changes with every input
// that can change its outcome (#348, Q74).
func TestKey(t *testing.T) {
	root := project(t)
	base := outcomes.Run{
		Root:        root,
		Tree:        scan(t, root),
		Files:       map[string]string{"calc_test.go": "package calc // edited\n"},
		Fingerprint: "go version go1.26.6 linux/amd64\n{}\n",
		ExecPrefix:  "docker compose run --rm -T go",
		Env:         []string{"A=1"},
		Command:     goTest,
	}
	key := base.Key()

	same := base
	same.Tree = scan(t, root)
	write(t, root, ".git/HEAD", "ref: refs/heads/other\n") // .git is no input
	same.Tree = scan(t, root)
	if same.Key() != key {
		t.Error("the same run (.git changed): want the same key")
	}

	changed := map[string]func(r *outcomes.Run){
		"project root": func(r *outcomes.Run) { r.Root = r.Root + "x" },
		"file content": func(r *outcomes.Run) {
			dir := project(t)
			write(t, dir, "calc.go", "package calc // changed\n")
			r.Tree = scan(t, dir)
		},
		"file added": func(r *outcomes.Run) {
			dir := project(t)
			write(t, dir, "sub.go", "package calc\n")
			r.Tree = scan(t, dir)
		},
		"file removed": func(r *outcomes.Run) {
			dir := project(t)
			if err := os.Remove(filepath.Join(dir, "calc.go")); err != nil {
				t.Fatal(err)
			}
			r.Tree = scan(t, dir)
		},
		"file renamed": func(r *outcomes.Run) {
			dir := project(t)
			if err := os.Rename(filepath.Join(dir, "calc.go"), filepath.Join(dir, "add.go")); err != nil {
				t.Fatal(err)
			}
			r.Tree = scan(t, dir)
		},
		"env and command split elsewhere": func(r *outcomes.Run) {
			r.Env = append(r.Env, "go")
			r.Command = outcomes.Of(func(limit func([]lang.Unit) time.Duration) []string { return goTestArgv(limit)[1:] })
		},
		"no files set": func(r *outcomes.Run) { r.Files = nil },
		"file set":     func(r *outcomes.Run) { r.Files = map[string]string{"calc_test.go": "package calc // other\n"} },
		"mutant set": func(r *outcomes.Run) {
			r.Files = map[string]string{"calc_test.go": base.Files["calc_test.go"], "calc.go": "package calc // mutant\n"}
		},
		"fingerprint": func(r *outcomes.Run) { r.Fingerprint = "go version go1.26.7 linux/amd64\n{}\n" },
		"exec prefix": func(r *outcomes.Run) { r.ExecPrefix = "" },
		"env":         func(r *outcomes.Run) { r.Env = []string{"A=2"} },
		"command": func(r *outcomes.Run) {
			r.Command = outcomes.Of(func(func([]lang.Unit) time.Duration) []string { return []string{"go", "test", "./..."} })
		},
		"file to other": func(r *outcomes.Run) { r.Files = map[string]string{"calc.go": base.Files["calc_test.go"]} },
	}
	for name, change := range changed {
		r := base
		change(&r)
		if r.Key() == key {
			t.Errorf("%s changed: want another key", name)
		}
	}
}

// The key gives a run's command the limit 0 (Q84): a run is found whatever
// limit it ran under.
func TestKeyLimitIsZero(t *testing.T) {
	root := project(t)
	run := func(argv func(limit func([]lang.Unit) time.Duration) []string) outcomes.Run {
		return outcomes.Run{Root: root, Tree: scan(t, root), Command: outcomes.Of(argv)}
	}
	limited := run(func(limit func([]lang.Unit) time.Duration) []string {
		return []string{"go", "test", "-timeout", limit(nil).String(), "./..."}
	})
	zero := run(func(func([]lang.Unit) time.Duration) []string {
		return []string{"go", "test", "-timeout", "0s", "./..."}
	})

	if limited.Key() != zero.Key() {
		t.Error("want the limit 0 in the key")
	}
}
