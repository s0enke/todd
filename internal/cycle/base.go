package cycle

import (
	"errors"
	"os/exec"
)

// KnownBase says git knows base, the tree-ish a checkpoint of the project
// at root is judged against (#276).
func KnownBase(root, base string) bool {
	verify := exec.Command("git", "rev-parse", "--verify", base)
	verify.Dir = root
	return verify.Run() == nil
}

// LockDiffers says lock, a file relative to root, differs from its version
// in base (#287); git failing tells no difference.
// ponytail: an untracked lock file is not in git's diff.
func LockDiffers(root, base, lock string) bool {
	var differs *exec.ExitError
	err := exec.Command("git", "-C", root, "diff", "--quiet", base, "--", lock).Run()
	return errors.As(err, &differs) && differs.ExitCode() == 1
}
