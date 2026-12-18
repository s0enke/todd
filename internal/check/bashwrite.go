package check

import (
	"errors"
	"path/filepath"

	"github.com/s0enke/todd/internal/bracket"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// BashWrite judges Bash call c of store s, which added or changed ch, its
// one code file, as a Write of ch's content (#1545): the file goes back to
// its content before the call, Check judges the call's content, and an
// allow brings the content back. A deny leaves it put back. A failure is a
// todd-error.
func BashWrite(l lang.Language, cfg runner.Config, s bracket.Store, c bracket.Call, ch bracket.Change) judge.Verdict {
	content, err := s.File(c.After, ch.Path)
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
