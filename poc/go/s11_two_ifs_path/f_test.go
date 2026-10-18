package s11_two_ifs_path

import "testing"

func TestA(t *testing.T) { if Score(true, false) != 1 { t.Fatal() } }
func TestB(t *testing.T) { if Score(false, true) != 2 { t.Fatal() } }
