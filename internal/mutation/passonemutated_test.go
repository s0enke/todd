package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// listedPassOne is a preparingPassOne that is also a Partitioner, so SetBy
// lists the package's mutants for pass one (#1137). It reads the listing's
// "k <id>" lines as mutants of calc.toy's line 2 with diff, and records the
// run SetBy hands its PassOneFor.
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
