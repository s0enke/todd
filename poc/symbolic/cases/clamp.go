package cases

// > vs >= is equivalent here: at x == 10 both return 10
func F(x int) int {
	if x > 10 {
		return 10
	}
	return x
}
