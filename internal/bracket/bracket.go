// Package bracket judges a Bash call that the Bracket's store compared
// (#1467, #1468): whether the call's code changes stay or go back. The
// store, which snapshots the tree before the call and compares the tree
// after it, sits behind the VCS port (internal/vcs). What is code is its
// caller's to say.
package bracket
