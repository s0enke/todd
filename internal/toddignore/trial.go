package toddignore

// Trial for #1671, not for merge: a core package reaches the Git adapter and
// starts a process. The lint job must fail on both imports.
import (
	_ "os/exec"

	_ "github.com/s0enke/todd/internal/git"
)
