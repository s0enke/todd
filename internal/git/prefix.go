package git

// Prefix is root's path in its repo, as git rev-parse --show-prefix gives
// it: slash-separated, with a trailing slash and newline; only the newline
// at the repo's top, and empty without a repo.
func Prefix(root string) []byte {
	rel, _ := command(root, "rev-parse", "--show-prefix").Output()
	return rel
}
