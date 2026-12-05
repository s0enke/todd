package golang

// Kept: whether new is old with lines deleted, by Go's tokens, and each
// line of old it kept with its line in new (#1026), matched as Deleted
// matches them.
func (Go) Kept(old, new []byte) (map[int]int, bool) {
	return keptLines(tokenLines(old), tokenLines(new))
}
