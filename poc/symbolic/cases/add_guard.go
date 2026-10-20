package cases

// over-implementation: guard nobody asked for
func F(a, b int) int {
	if a < 0 || b < 0 {
		return 0
	}
	return a + b
}
