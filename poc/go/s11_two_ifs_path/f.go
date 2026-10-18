package s11_two_ifs_path

func Score(a, b bool) int {
	r := 0
	if a {
		r += 1
	}
	if b {
		r += 2
	}
	return r
}
