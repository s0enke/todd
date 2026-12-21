package toy

import "testing"

// A "#toy:testing" line in a function joins the skeleton after the lines
// above it (#1684, roborev 2692).
func TestShapeTestingMarkerInAFunctionJoinsTheSkeleton(t *testing.T) {
	got, err := Toy{}.Shape([]byte(". ./calc.toy\nseed() {\n#toy:testing\n\techo 1\n}\n"))

	if want := ". ./calc.toy\n#toy:testing\n"; err != nil || got.Skeleton != want {
		t.Errorf("skeleton %q (%v), want %q", got.Skeleton, err, want)
	}
}
