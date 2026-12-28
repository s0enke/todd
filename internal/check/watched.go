package check

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/vcs"
)

// watched is the port of a checkpoint. It has no behaviour yet: the tests of
// #2161 come first.
type watched struct{ vcs.VCS }

func watch(v vcs.VCS, _ string) watched { return watched{v} }

func (watched) or(v judge.Verdict) judge.Verdict { return v }

func sure(_ vcs.VCS, v judge.Verdict) judge.Verdict { return v }
