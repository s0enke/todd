package golang

import (
	"encoding/json"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// goMutesting is the pinned mutation tool. It needs Go >= 1.25.5
// (GOTOOLCHAIN=auto fetches it).
const goMutesting = "github.com/jonbaldie/go-mutesting/cmd/go-mutesting@v0.0.0-20260517115904-2b96df113935"

// Mutation runs go-mutesting on the production files of the package in dir
// (relative to the project root), only the functions funcs unless nil. The
// target stays the package dir (#99). It writes report.json into the root.
func (Go) Mutation(dir string, timeout time.Duration, funcs []string) (argv []string, report string) {
	secs := max(1, int(math.Ceil(timeout.Seconds())))
	argv = []string{"go", "run", goMutesting, "--exec-timeout=" + strconv.Itoa(secs)}
	if funcs != nil {
		argv = append(argv, "--match=^("+strings.Join(funcs, "|")+")$")
	}
	return append(argv, "./"+filepath.ToSlash(dir)), "report.json"
}

// ParseMutation reads report.json: detected are the killed and the timed
// out mutants.
func (Go) ParseMutation(report []byte) ([]lang.Mutant, error) {
	type entry struct {
		Mutator struct {
			MutatorName       string
			OriginalFilePath  string
			OriginalStartLine int
		}
		Diff string
	}
	var r struct{ Killed, Timeouted []entry }
	if err := json.Unmarshal(report, &r); err != nil {
		return nil, err
	}
	var detected []lang.Mutant
	for _, e := range append(r.Killed, r.Timeouted...) {
		detected = append(detected, lang.Mutant{
			File:    e.Mutator.OriginalFilePath,
			Line:    e.Mutator.OriginalStartLine,
			Mutator: e.Mutator.MutatorName,
			Diff:    e.Diff,
		})
	}
	return detected, nil
}
