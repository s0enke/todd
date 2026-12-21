package outcomes

import "github.com/s0enke/todd/internal/git"

// Start opens the store in Dir(cache) for a check: base holds the project
// root, the exec prefix and the env; Start adds the root's tree and the
// adapter's toolchain fingerprint, which run runs. nil, so the check runs
// uncached, when the adapter has no fingerprint, it fails or the tree
// can't be read.
func Start(cache string, adapter any, base Run, run func(argv []string) (stdout []byte, exit int, timedOut bool, err error)) *Check {
	fingerprint, ran := Fingerprinted(adapter, run)
	return StartWith(git.Adapter{}, cache, base, fingerprint, ran)
}
