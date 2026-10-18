package s10_loop_many

import "testing"

func TestEmpty(t *testing.T) { if Total(nil) != 0 { t.Fatal() } }
func TestOne(t *testing.T)   { if Total([]int{3}) != 3 { t.Fatal() } }
func TestMany(t *testing.T)  { if Total([]int{1, 2}) != 3 { t.Fatal() } }
