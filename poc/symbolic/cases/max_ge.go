package cases

// equivalent: >= vs > at a == b
func F(a, b int) int {
	if a >= b {
		return a
	}
	return b
}
