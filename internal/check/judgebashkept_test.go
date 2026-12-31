package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// keptBashRun is judgeBashRun of a green toy project of files: committed,
// its last green saved, the snapshot of call "call" taken, then change run
// as the call's command.
func keptBashRun(t *testing.T, files map[string]string, change func(root string)) git.Store {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	s := git.Store{Root: root, Dir: t.TempDir()}
	if err := s.Snapshot("call"); err != nil {
		t.Fatal(err)
	}
	change(root)
	return s
}

// keptBashFiles is bashWriteFiles with more set (path -> content).
func keptBashFiles(more map[string]string) map[string]string {
	files := map[string]string{}
	for f, c := range bashWriteFiles {
		files[f] = c
	}
	for f, c := range more {
		files[f] = c
	}
	return files
}

// A kept tree call maps the tree on disk beside the record (#1565): the
// tree check's maps were of a temp dir that is gone, and the next refactor
// reads the last green's map of each production file.
func TestJudgeBashOfTwoFilesKeptMapsTheTree(t *testing.T) {
	// The map runs in a shadow copy, with the project root as TODD_ROOT,
	// which only the root has .git in (#287).
	t.Setenv("TODD_EXEC", `test -d "$TODD_ROOT/.git" &&`)
	files := keptBashFiles(map[string]string{
		"sub.toy":       "sub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\n. ./sub.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\n",
	})
	s := keptBashRun(t, files, func(root string) {
		// A run of the green tree before the call, as in the corpus: its
		// map is the nearest one when the call's tree has none.
		if _, _, _, problem := runner.Tests(toy.Toy{}, runner.WithProject(git.Adapter{}, runner.LoadConfig(), root), root, nil); problem != "" {
			t.Fatal(problem)
		}
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo \"$(($1 + $2))\"\n}\n")
		fixture.WriteFile(t, filepath.Join(root, "sub.toy"), "sub() {\n\techo \"$(($1 - $2))\"\n}\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "tree" || got.Verdict.Cause != "refactor" || got.Reason != "" {
		t.Fatalf("got route %q, %s %q, put back %q; want tree, allow refactor, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	r, _ := base.Load(s.Root)
	m, ok := base.Map(runwire.Kept, toy.Toy{}, runner.WithProject(git.Adapter{}, runner.LoadConfig(), s.Root), s.Root)
	for _, f := range []string{"calc.toy", "sub.toy"} {
		if !ok || m.Tree.Files[f] != r.Files[f] {
			t.Errorf("the map's %s is %q, want the record's %q (map found: %v)", f, m.Tree.Files[f], r.Files[f], ok)
		}
	}

	// The fix of an own wrong test after the call reads that map (the
	// corpus's bash/tree-call-then-own-wrong-test).
	test := filepath.Join(s.Root, "calc_test.toy")
	wrong := files["calc_test.toy"] + "test_add_more() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
	if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, "calc_test.toy", wrong); v.Verdict != "allow" || v.Cause != "red" {
		t.Fatalf("the wrong test: got %s %q (%s), want allow red", v.Verdict, v.Cause, v.Reason)
	}
	fixture.WriteFile(t, test, wrong)
	fixed := files["calc_test.toy"] + "test_add_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
	if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, "calc_test.toy", fixed); v.Verdict != "allow" || v.Cause != "refactor" {
		t.Errorf("the fix: got %s %q (%s), want allow refactor", v.Verdict, v.Cause, v.Reason)
	}
}

// A kept write that leaves a test failing does not move the record: the
// tree check did not run, and the tree is red.
func TestJudgeBashOfAKeptRedWriteMovesNoRecord(t *testing.T) {
	s := keptBashRun(t, bashWriteFiles, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "write" || got.Verdict.Cause != "red" || got.Reason != "" {
		t.Fatalf("got route %q, %s %q, put back %q; want write, allow red, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	r, _ := base.Load(s.Root)
	if changed := r.ChangedBy(git.Adapter{}, s.Root); !slices.Equal(changed, []string{"calc_test.toy"}) {
		t.Errorf("files that differ from the record: %v, want calc_test.toy", changed)
	}
}

// keptLockedToy is toy with a vendor folder mounted for toy.lock.
type keptLockedToy struct{ toy.Toy }

func (keptLockedToy) Vendor() (dir, lock string) { return "vendor", "toy.lock" }

// A tree call that changes the lock file is skipped: the check ran
// nothing, so the record stays.
func TestJudgeBashOfASkippedTreeCallMovesNoRecord(t *testing.T) {
	s := keptBashRun(t, keptBashFiles(map[string]string{"toy.lock": "a\n"}), func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "toy.lock"), "b\n")
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"# a note\n")
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"# a note\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, keptLockedToy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "tree" || got.Verdict.Cause != "skipped" || got.Reason != "" {
		t.Fatalf("got route %q, %s %q, put back %q; want tree, allow skipped, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	r, _ := base.Load(s.Root)
	if changed := r.ChangedBy(git.Adapter{}, s.Root); !slices.Equal(changed, []string{"calc.toy", "calc_test.toy", "toy.lock"}) {
		t.Errorf("files that differ from the record: %v, want calc.toy, calc_test.toy, toy.lock", changed)
	}
}

// A tree call that goes back writes no map beside the record: the record
// stays where it was.
func TestJudgeBashOfAPutBackTreeCallWritesNoMap(t *testing.T) {
	s := keptBashRun(t, bashWriteFiles, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(sub 5 3)\" = 3 ]\n}\n")
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"sub() {\n\techo $(($1 - $2))\n}\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "tree" || got.Reason == "" {
		t.Fatalf("got route %q, %s %q, put back %q; want tree, put back", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	if _, ok := runwire.Kept.LastGreen(s.Root); ok {
		t.Error("a map beside the record, want none")
	}
}

// A kept code-unchanged call ran no test, so it leaves the record and its
// map where they were while a file that is no code differs from the record
// (roborev 2827): no run saw data.txt's new content, changed before the
// call, so the check's own comparison with the tree before it misses it.
func TestJudgeBashOfACodeUnchangedCallBesideADataChangeMovesNoRecord(t *testing.T) {
	if (toy.Toy{}).Classify("data.txt") != lang.Other {
		t.Fatal("data.txt is code")
	}
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	files := keptBashFiles(map[string]string{"data.txt": "a\n"})
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "b\n") // kept unjudged: no code
	s := git.Store{Root: root, Dir: t.TempDir()}
	if err := s.Snapshot("call"); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"# a note\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"# a note\n")

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "tree" || got.Verdict.Cause != "code-unchanged" || got.Reason != "" {
		t.Fatalf("got route %q, %s %q, put back %q; want tree, allow code-unchanged, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	r, _ = base.Load(s.Root)
	if changed := r.ChangedBy(git.Adapter{}, s.Root); !slices.Equal(changed, []string{"calc.toy", "calc_test.toy", "data.txt"}) {
		t.Errorf("files that differ from the record: %v, want calc.toy calc_test.toy data.txt", changed)
	}
	if _, ok := runwire.Kept.LastGreen(s.Root); ok {
		t.Error("a map beside the record, want none")
	}
}

// A kept call that deletes one code file takes the tree route and moves
// the record to the tree without it.
func TestJudgeBashOfAKeptDeletionMovesTheRecord(t *testing.T) {
	if (toy.Toy{}).Classify("mul.toy") != lang.Production {
		t.Fatal("mul.toy is no production file")
	}
	s := keptBashRun(t, keptBashFiles(map[string]string{"mul.toy": "mul() {\n\techo $(($1 * $2))\n}\n"}), func(root string) {
		if err := os.Remove(filepath.Join(root, "mul.toy")); err != nil {
			t.Fatal(err)
		}
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "tree" || got.Verdict.Verdict != "allow" || got.Reason != "" {
		t.Fatalf("got route %q, %s %q, put back %q; want tree, allow, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	r, _ := base.Load(s.Root) // git still lists mul.toy, so ChangedBy names it
	if _, ok := r.Files["mul.toy"]; ok {
		t.Errorf("after allow %q the record (head %q) holds mul.toy: %v, want it gone", got.Verdict.Cause, r.Head, r.Files)
	}
}
