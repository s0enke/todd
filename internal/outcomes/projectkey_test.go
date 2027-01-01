package outcomes_test

import (
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// The project takes the place of the root's path in the key and in the
// environment, also in TODD_ROOT (#2079); without one the path counts. The
// values are sha256 over the length-prefixed fields, computed by hand.
func TestProjectInTheKey(t *testing.T) {
	run := func(root, project string) outcomes.Run {
		return outcomes.Run{
			Root:        root,
			Project:     project,
			Tree:        outcomes.Tree{"a.go": "1111", "b/c.go": "2222"},
			Fingerprint: "go1.26.6\n",
			ExecPrefix:  "docker compose run --rm -T go",
			Env:         []string{"A=1", "TODD_ROOT=" + root},
			Command:     goTest,
		}
	}
	for name, c := range map[string]struct {
		run              outcomes.Run
		key, environment string
	}{
		"a project":                 {run("/p", "one:"), "c0f96b08416ba4fe42a837df14c91054bfab25ed9b78834586af8696ea65cd96", "4257978500cbe22d10777077fcc7c1dfc88655c5a27870bcc9dfd99b1772a922"},
		"the project, another path": {run("/q", "one:"), "c0f96b08416ba4fe42a837df14c91054bfab25ed9b78834586af8696ea65cd96", "4257978500cbe22d10777077fcc7c1dfc88655c5a27870bcc9dfd99b1772a922"},
		"no project":                {run("/p", ""), "6dd3512705949045397efd42f498e93435afb993de200abfc91f79b1b008d82c", "cc967b969ba8fbb8126582f3de469f02b3feb58ae70446288c76e9f0494a7956"},
	} {
		key := c.run.Key()
		if got := hex.EncodeToString(key[:]); got != c.key {
			t.Errorf("%s: key %s, want %s", name, got, c.key)
		}
		if got := c.run.Environment(); got != c.environment {
			t.Errorf("%s: environment %s, want %s", name, got, c.environment)
		}
		if got := c.run.Env[1]; got != "TODD_ROOT="+c.run.Root {
			t.Errorf("%s: the run's own env has %s after the key, want the path", name, got)
		}
	}
}

// What a check stored is found from another copy of the project with the same
// files (#2079), and only there: not from another project, and not after a
// change of a file, also of one that git ignores.
func TestAnotherCopyOfTheProjectFindsWhatOneStored(t *testing.T) {
	files := map[string]string{".gitignore": "local.env\n", "calc.go": "package calc\n"}
	dir := filepath.Join(t.TempDir(), "outcomes")
	report := []byte("a report")
	start := func(root, project string) *outcomes.Check {
		base := outcomes.Run{Root: root, Project: project, Env: []string{"TODD_ROOT=" + root}}
		return outcomes.StartWith(git.Adapter{}, dir, base, []byte("toolchain"), true)
	}
	copied := func(changed map[string]string) string {
		root := fixture.Committed(t, files)
		fixture.WriteFiles(t, root, map[string]string{"local.env": "A=1\n"})
		fixture.WriteFiles(t, root, changed)
		return root
	}
	one := start(copied(nil), "one:")
	one.Put(edited, goTest, outcomes.Outcome{Result: lang.Red})
	one.PutReport(edited, mutago, report)

	for name, c := range map[string]struct {
		changed map[string]string
		project string
		hit     bool
	}{
		"the same files":            {nil, "one:", true},
		"another project":           {nil, "two:", false},
		"no project":                {nil, "", false},
		"a changed file":            {map[string]string{"calc.go": "package calc // changed\n"}, "one:", false},
		"a changed file, ignored":   {map[string]string{"local.env": "A=2\n"}, "one:", false},
		"a folder below the top":    {nil, "one:sub/", false},
		"another ignored file more": {map[string]string{"sub/local.env": "A=1\n"}, "one:", false},
	} {
		other := start(copied(c.changed), c.project)
		if o, ok := other.Get(edited, goTest); ok != c.hit || ok && o.Result != lang.Red {
			t.Errorf("%s: the run %+v (hit %v), want hit %v", name, o, ok, c.hit)
		}
		if r, _, ok := other.ReportFrom(edited, mutago); ok != c.hit || ok && string(r) != string(report) {
			t.Errorf("%s: the report %q (hit %v), want hit %v", name, r, ok, c.hit)
		}
	}
}
