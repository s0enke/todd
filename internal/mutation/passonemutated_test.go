package mutation

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// listedPassOne is a preparingPassOne that is also a Partitioner, so Set lists
// the package's mutants for pass one (#1137). It reads the listing's "k <id>"
// lines as mutants of calc.toy's line 2 with diff, and records the run Set
// hands its PassOneFor.
type listedPassOne struct {
	preparingPassOne
	diff string
	got  *lang.PassOneRun
}

func (listedPassOne) Parts(_ []byte, n int) ([]map[string]string, error) {
	return make([]map[string]string, n), nil
}

func (listedPassOne) Part(argv []string) []string { return argv }

func (p listedPassOne) ParseMutation(b []byte) ([]lang.Mutant, error) {
	var out []lang.Mutant
	for _, id := range reportIDs(b, "k") {
		out = append(out, lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: p.diff, ID: id})
	}
	return out, nil
}

func (p listedPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	*p.got = run
	return p.preparingPassOne.PassOneFor(run)
}

func newListedPassOne(t *testing.T, diff string, got *lang.PassOneRun) listedPassOne {
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	return listedPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\n' > report"}}, diff, got}
}

// Core applies each listed mutant's diff and sends the mutated file in Set's
// pass-one run, by mutant ID (#1137): the adapter only writes it.
func TestSetPassOneSendsMutatedFiles(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	l := newListedPassOne(t, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got)
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	if want := map[string]string{"L1": "add() {\n:\n}\n"}; !maps.Equal(got.Mutated, want) {
		t.Errorf("mutated %v; want %v", got.Mutated, want)
	}
}

// A listed mutant whose diff does not apply is a problem Set reports (#1137),
// as in pass two.
func TestSetPassOneReportsAnUnappliableDiff(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	l := newListedPassOne(t, "@@ -2 +2 @@\n-\tno such line\n+:\n", &got)
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	_, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if !strings.HasPrefix(problem, "todd could not apply the mutant calc.toy:2 statement/remove") {
		t.Errorf("problem %q; want the diff that does not apply", problem)
	}
}
