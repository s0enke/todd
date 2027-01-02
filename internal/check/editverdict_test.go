package check

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// editVerdict is the verdict of judgeEdit with the real maps broker and the
// file store of the kept maps.
func editVerdict(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	v, _ := judgeEdit(runwire.Broker, runwire.Kept, vcs, l, c, root, file, content)
	return v
}
