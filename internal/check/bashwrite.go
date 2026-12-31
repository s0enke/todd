package check

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// BashWrite judges Bash call c of store s, the Bracket's store behind the
// VCS port, as a Write of its content when c added or changed one code
// file of the project at root (#1545): the file goes back to
// its content before the call, Check judges the call's content, and an
// allow brings the content back. A deny leaves it put back. A failure,
// or a call that is no such Write, is a todd-error and goes back.
func BashWrite(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, cfg runner.Config, root string, s vcs.Store, c vcs.Call) judge.Verdict {
	ch, ok := c.Write()
	if !ok { // its other files would go unjudged
		return judge.Denied("todd-error", errors.Join(errors.New("todd judges as a Write only a Bash call that adds or changes one code file: put back"), s.PutBack(c)).Error())
	}
	path := filepath.Join(root, filepath.FromSlash(ch.Path))
	content, err := os.ReadFile(path) // as the call left it
	if err = errors.Join(err, s.PutBack(c)); err != nil {
		return judge.Denied("todd-error", "todd could not put the Bash call's write back to judge it ("+err.Error()+")")
	}
	v := Check(broker, kept, vcs, l, cfg, root, filepath.FromSlash(ch.Path), string(content))
	if v.Verdict != "allow" {
		return v
	}
	// Redo restores the tree after the call: the file must come back as judged.
	var now []byte
	if err = s.Redo(c); err == nil {
		now, err = os.ReadFile(path)
	}
	if err != nil || !bytes.Equal(now, content) {
		return judge.Denied("todd-error", errors.Join(errors.New("todd could not bring back the Bash call's allowed write as judged: put back"), err, s.PutBack(c)).Error())
	}
	return v
}
