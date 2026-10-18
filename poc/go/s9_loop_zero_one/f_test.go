package s9_loop_zero_one

import "testing"

func TestEmpty(t *testing.T) { if Total(nil) != 0 { t.Fatal() } }
func TestOne(t *testing.T)   { if Total([]int{3}) != 3 { t.Fatal() } }
