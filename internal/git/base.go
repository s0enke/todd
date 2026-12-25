package git

import (
	"errors"
	"os/exec"
)

// Knows says git knows rev, a revision or another tree-ish, in the repo
// that holds root; false without a repo. A full object id counts as known
// also when the repo has no such object: rev-parse --verify does not look.
func (Adapter) Knows(root, rev string) bool {
	return command(root, "rev-parse", "--verify", rev).Run() == nil
}

// Differs says name, a file relative to root, differs on disk from its
// version at rev; false for a file git does not track, and when git cannot
// tell. Outside a repo git diff compares two paths and exits 1 for a missing
// one, as for a difference: so git must know rev first.
func (a Adapter) Differs(root, rev, name string) bool {
	return a.Knows(root, rev) && lockDiffers(root, rev, name)
}

// lockDiffers says lock, a file relative to root, differs from its version
// in base (#287); git failing tells no difference.
// ponytail: an untracked lock file is not in git's diff.
func lockDiffers(root, base, lock string) bool {
	var differs *exec.ExitError
	err := command(root, "diff", "--quiet", base, "--", lock).Run()
	return errors.As(err, &differs) && differs.ExitCode() == 1
}
