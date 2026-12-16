package mutation

import (
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// shardResolving is a resolving toy whose rerun logs the argv it reruns to
// the file argvs and kills the mutant.
type shardResolving struct {
	resolving
	argvs string
}

func (r shardResolving) Rerun(argv []string, id string) []string {
	return []string{"sh", "-c", fmt.Sprintf("echo %q >> %s; echo 'k %s' > report", strings.Join(argv, " "), r.argvs, id)}
}

// Planned: a mutant's run is this fake's Rerun; shardResolving has no
// preamble. Its own, so it reruns through its Rerun, not resolving's.
func (r shardResolving) Planned(argv []string, run lang.MutationRun) []string {
	if run.Mutant != "" {
		return r.Rerun(argv, run.Mutant)
	}
	return argv
}

// funcsRun is a mutation run of funcs that logs them, comma-joined, to the
// file runs and reports each function's mutant escaped, but U's
// unconfirmed (beside a killed one, so not every mutant errored).
type funcsRun struct {
	lang.Language
	runs string
}

func (f funcsRun) Mutation(_ string, funcs []string) ([]string, string) {
	script := fmt.Sprintf("echo %s >> %s; ", strings.Join(funcs, ","), f.runs)
	for _, fn := range funcs {
		if fn == "U" {
			script += "echo 'u U' >> report; echo 'k Uk' >> report; "
			continue
		}
		script += fmt.Sprintf("echo 'e %s' >> report; ", fn)
	}
	return []string{"sh", "-c", script}, "report"
}
