package check

import (
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// wayOut adds a way out to a test-passes deny. If a test failed in the map of
// the record, the record is of a red start: wayOut names the production files
// changed since then, as the fix of that test is allowed with them back
// (#1703). Else it is headHint, also if the map is behind the record: a green
// test edit moved the record, so the red start is over.
func wayOut(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, v judge.Verdict, root string) judge.Verdict {
	if v.Cause != "test-passes" {
		return v
	}
	r, saved := base.Load(root)
	if m := base.MapAgainst(kept, l, c, root, r); !saved || !m.Held() || m.Behind() != "" || covermap.Green(m.Map) {
		return headHint(vcs, l, v, root)
	}
	var changed []string // never empty: with production as at the start, no check says test-passes (#1104)
	for _, f := range r.ChangedBy(vcs, root) {
		if l.Classify(filepath.FromSlash(f)) == lang.Production {
			changed = append(changed, f)
		}
	}
	v.Reason += ". The tests were red at the start, and production code changed since then. Put " + strings.Join(changed, " ") + " back to its content at the start, then make this edit again. If that content is committed, git checkout HEAD -- <file> does it. Delete a file that is new since the start. Or make the failing test pass with production code (#1703)"
	return v
}
