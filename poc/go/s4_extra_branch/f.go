package s4_extra_branch

func Add(a, b int) int {
	if a < 0 {
		panic("negative")
	}
	return a + b
}
