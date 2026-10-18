package s12_type_exhaustive

import "testing"

func TestRed(t *testing.T)   { if Next(Red) != Green { t.Fatal() } }
func TestGreen(t *testing.T) { if Next(Green) != Red { t.Fatal() } }
