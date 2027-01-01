package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// refactorOf is a checker that allows every edit, naming its content, with
// one event.
func refactorOf(_ vcs.VCS, _ lang.Language, _ runner.Config, _, _, content string) (judge.Verdict, []domainevent.Event) {
	return judge.Verdict{Verdict: "allow", Cause: "refactor", Reason: content}, []domainevent.Event{mapRun}
}

// profiles are the profile files below dir that hold something.
func profiles(t *testing.T, dir string) (cpu, traces int) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case len(b) > 0 && filepath.Base(f) == "cpu.pprof":
			cpu++
		case len(b) > 0 && filepath.Base(f) == "trace.out":
			traces++
		}
	}
	return cpu, traces
}

// With TODD_PROFILE naming a directory, each check writes its own CPU
// profile and execution trace there, and its verdict stays (#1463).
func TestProfiledWritesAPairForEachCheck(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TODD_PROFILE", dir)
	edit := profiled(refactorOf)

	for _, content := range []string{"one", "two"} {
		if v, events := edit(nil, nil, runner.Config{}, "", "", content); v.Reason != content || v.Verdict != "allow" || len(events) != 1 {
			t.Errorf("verdict %v, events %v; want the check's own, for %q", v, events, content)
		}
	}

	if cpu, traces := profiles(t, dir); cpu != 2 || traces != 2 {
		t.Errorf("%d CPU profiles and %d traces after two checks; want 2 and 2", cpu, traces)
	}
}

// Without TODD_PROFILE a check writes no profile, also not to the
// temporary directory (#1463).
func TestProfiledIsOffByDefault(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TODD_PROFILE", "")

	v, _ := profiled(refactorOf)(nil, nil, runner.Config{}, "", "", "one")

	left, err := os.ReadDir(tmp)
	if v.Reason != "one" || err != nil || len(left) != 0 {
		t.Errorf("verdict %v, files %v (%v); want the check's own verdict and no file", v, left, err)
	}
}

// A directory that is not there costs the profile, never the verdict, and
// stderr says so (#1463).
func TestProfiledKeepsTheVerdictWithoutItsDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	t.Setenv("TODD_PROFILE", missing)
	stderr, was := tempFile(t, ""), os.Stderr
	os.Stderr = stderr
	defer func() { os.Stderr = was }()

	v, _ := profiled(refactorOf)(nil, nil, runner.Config{}, "", "", "one")

	said, _ := os.ReadFile(stderr.Name())
	if v.Reason != "one" || len(said) == 0 {
		t.Errorf("verdict %v, stderr %q; want the check's own verdict and why there is no profile", v, said)
	}
}
