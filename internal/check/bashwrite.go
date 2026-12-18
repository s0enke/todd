package check

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/bracket"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// BashWrite judges Bash call c of store s, which added or changed one
// code file, as a Write of its content (#1545): the file goes back to
// its content before the call, Check judges the call's content, and an
// allow brings the content back. A deny leaves it put back. A failure,
// or a call that is no such Write, is a todd-error and goes back.
func BashWrite(l lang.Language, cfg runner.Config, s bracket.Store, c bracket.Call) judge.Verdict {
	ch, ok := c.Write()
	if !ok { // its other files would go unjudged
		return judge.Denied("todd-error", errors.Join(errors.New("todd judges as a Write only a Bash call that adds or changes one code file: put back"), s.PutBack(c)).Error())
	}
	content, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(ch.Path))) // as the call left it
	if err = errors.Join(err, s.PutBack(c)); err != nil {
		return judge.Denied("todd-error", "todd could not put the Bash call's write back to judge it ("+err.Error()+")")
	}
	v := Check(l, cfg, s.Root, filepath.FromSlash(ch.Path), string(content))
	if v.Verdict != "allow" {
		return v
	}
	if err := s.Redo(c); err != nil {
		return judge.Denied("todd-error", "todd could not bring back the Bash call's allowed write ("+err.Error()+")")
	}
	return v
}
