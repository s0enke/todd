package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// parsingGo is Go that parses through the exec prefix (lang.Parser): its
// parse command keeps its stdin in log and prints it back, and the sources
// it reads parse as Go's.
type parsingGo struct {
	golang.Go
	log string
}

func (k parsingGo) ParseCommand() []string {
	return []string{"sh", "-c", `tee -a "$1"`, "sh", k.log}
}

func (parsingGo) ParseSources(stdout []byte) (map[string]lang.Parsed, error) {
	var sources map[string]string
	if err := json.Unmarshal(stdout, &sources); err != nil {
		return nil, err
	}
	g := golang.Go{}
	parses := map[string]lang.Parsed{}
	for k, src := range sources {
		shape, err := g.Shape([]byte(src))
		if err != nil {
			continue
		}
		tests, _ := g.Tests([]byte(src))
		nonTests, _ := g.NonTests([]byte(src))
		stmts, _ := g.StatementLines([]byte(src))
		parses[k] = lang.Parsed{Shape: shape, Tests: tests, NonTests: nonTests, Stmts: stmts}
	}
	return parses, nil
}

// A checkpoint of an adapter that parses through the exec prefix parses
// there (#305), with the sources on the command's stdin. Its runs know the
// project root (TODD_ROOT): here the exec prefix fails without it.
func TestCheckTreeParsesThroughExecPrefix(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": treeMod, "calc.go": treeAdd("a + b"), "calc_test.go": treeTest})
	fixture.WriteFile(t, filepath.Join(root, "calc.go"), treeAdd("b + a"))
	l := parsingGo{log: filepath.Join(t.TempDir(), "stdin")}
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\n[ -n \"$TODD_ROOT\" ] || exit 9\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}

	got := CheckTree(l, runner.ConfigFrom([]string{"TODD_EXEC=" + prefix, "TODD_TEST_TIMEOUT=60s"}), root, "HEAD")

	stdin, _ := os.ReadFile(l.log) // no file: no parse there
	if got.Verdict != "allow" || len(stdin) == 0 {
		t.Errorf("got %+v, parse stdin %q; want allow, and the sources on the parse's stdin", got, stdin)
	}
}
