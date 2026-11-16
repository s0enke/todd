package check

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/runner"
)

// treeOfProject is a committed Go project with Add and TestAdd, plus files.
func treeOfProject(t *testing.T, files map[string]string) string {
	t.Helper()
	all := map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	}
	for f, src := range files {
		all[f] = src
	}
	return fixture.Committed(t, all)
}

// The files git ignores (.env, generated code) are in the judged tree too, as
// in the project (#280): here a test reads one.
func TestCheckTreeOfKeepsIgnoredFiles(t *testing.T) {
	test := "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestLimit(t *testing.T) {\n\tif b, err := os.ReadFile(\"limit.txt\"); err != nil || string(b) != \"5\" {\n\t\tt.Fatal(b, err)\n\t}\n}\n"
	root := treeOfProject(t, map[string]string{"calc_test.go": test, ".gitignore": "limit.txt\n"})
	fixture.WriteFile(t, filepath.Join(root, "limit.txt"), "5")

	got := CheckTreeOf(golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD", "HEAD^{tree}")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}

// A checkpoint of a tree-ish keeps the project's map of HEAD (#280): the next
// one takes it instead of building it again in its own worktree.
func TestCheckTreeOfKeepsHeadMap(t *testing.T) {
	root := treeOfProject(t, nil)
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})

	CheckTreeOf(golang.Go{}, c, root, "HEAD", "HEAD^{tree}")
	head, ok := covcache.LoadHead(root)
	if !ok {
		t.Fatal("the project has no map of HEAD")
	}
	head.Deps = map[string][]string{"taken": nil} // read only on import changes
	if err := covcache.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}
	CheckTreeOf(golang.Go{}, c, root, "HEAD", "HEAD^{tree}")

	again, _ := covcache.LoadHead(root)
	if _, taken := again.Deps["taken"]; !taken {
		t.Errorf("deps %v: the map of HEAD was built again", again.Deps)
	}
}

// A tree-ish named as the project names it (#280): HEAD^ HEAD judges the last
// commit, not the edits made since. In the worktree, HEAD is the base.
func TestCheckTreeOfLastCommit(t *testing.T) {
	root := treeOfProject(t, nil)
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	fixture.WriteFile(t, filepath.Join(root, "calc_test.go"), strings.Replace(test, "!= 5", "!= 6", 1))
	if out, err := exec.Command("git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "red").CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.go"), test)

	got := CheckTreeOf(golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD^", "HEAD")

	if got.Verdict != "deny" || got.Cause != "red" {
		t.Errorf("got %s %q (%s), want deny red", got.Verdict, got.Cause, got.Reason)
	}
}

// A base or a tree git does not know is todd's error (#280).
func TestCheckTreeOfUnknownTreeish(t *testing.T) {
	root := treeOfProject(t, nil)
	for _, args := range [][2]string{{"nope", "HEAD^{tree}"}, {"HEAD", "nope"}} {
		got := CheckTreeOf(golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, args[0], args[1])

		if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "nope") {
			t.Errorf("%v: got %s %q (%s), want deny todd-error naming nope", args, got.Verdict, got.Cause, got.Reason)
		}
	}
}

// A PHP checkpoint runs its tests without vendor/ in the shadow copy: the
// exec prefix mounts it (#287). This prefix reports green only when vendor/
// is not there, and otherwise runs Codeception, which is not there either.
func TestPHPShadowCopyLeavesOutVendor(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"composer.json": "{}\n", ".gitignore": "vendor/\n", "src/Calc.php": "<?php\n"})
	fixture.WriteFile(t, filepath.Join(root, "vendor", "autoload.php"), "<?php\n")
	prefix := `TODD_EXEC=[ ! -e vendor ] && echo '<testsuites><testsuite tests="1"/></testsuites>' && exit 0;`

	got := CheckTree(php.New(root), runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", prefix}), root, "HEAD")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}

// subdirProject is a committed git repo whose Go project is in sub/.
func subdirProject(t *testing.T, prod string) string {
	t.Helper()
	return fixture.Committed(t, map[string]string{
		"sub/go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"sub/calc.go":      prod,
		"sub/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
}

// A project in a subdir of its git repo reads HEAD's files from the project
// root, not the repo root: a checkpoint judges the changed lines only, not
// untested code it did not touch.
func TestCheckTreeProjectInSubdir(t *testing.T) {
	prod := "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n"
	root := subdirProject(t, prod)
	fixture.WriteFile(t, filepath.Join(root, "sub", "calc.go"), strings.Replace(prod, "a + b", "b + a", 1))

	got := CheckTree(golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), filepath.Join(root, "sub"), "HEAD")

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (%s), want allow", got.Verdict, got.Cause, got.Reason)
	}
}

// In a subdir project, changed tests run on the base's production code as
// HEAD has it there: they pass, so the change is a refactor (Q75).
func TestCheckTreeProjectInSubdirBaseGreen(t *testing.T) {
	prod := "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
	root := subdirProject(t, prod)
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"Add(2, 3) should be 5\")\n\t}\n}\n"
	fixture.WriteFile(t, filepath.Join(root, "sub", "calc_test.go"), test)
	fixture.WriteFile(t, filepath.Join(root, "sub", "calc.go"), strings.Replace(prod, "a + b", "b + a", 1))

	got := CheckTree(golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), filepath.Join(root, "sub"), "HEAD")

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}
