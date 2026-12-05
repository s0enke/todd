package toy

// Kept: whether new is old with lines deleted, by toy's words, and each
// line of old it kept with its line in new (#1026), matched as Deleted
// matches them.
func (Toy) Kept(old, new []byte) (map[int]int, bool) {
	return keptLines(wordLines(old), wordLines(new))
}
