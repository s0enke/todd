package check

import (
	"encoding/json"
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// Result prints the test result of the project at dir as JSON on stdout.
// The tests run in a shadow copy, so the analysis never touches the
// project. problem says why there is no result, or is "".
func Result(vcs vcs.VCS, l lang.Language, c runner.Config, dir string) (problem string) {
	if l == nil {
		return "todd found no project root at or above " + dir + ": run todd inside a project (a go.mod marks one)"
	}
	c = runner.WithProject(vcs, c, dir)
	if c.Bad != nil {
		problem = c.Bad.Error()
	} else if shadow, err := runner.ShadowCopy(vcs, dir, runner.VendorOf(l)...); err != nil {
		problem = "todd could not copy the project (" + err.Error() + ")"
	} else {
		var r lang.Result
		var cause string
		r, cause, problem = testResult(l, c, shadow, nil)
		_ = os.RemoveAll(shadow)
		if problem == "" {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]string{"result": r.String(), "cause": cause})
		}
	}
	return problem
}
