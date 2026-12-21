package toy

import "testing"

// Each line the dependency listing counts as "#toy:testing" (grep -x: any
// line, the last one without a newline too) changes the shape; another
// comment there does not (#1684, roborev 2686).
func TestShapeKeepsEachFormOfTheTestingMarker(t *testing.T) {
	for _, tc := range []struct {
		name, src, with string
		differs         bool
	}{
		{"a last line without a newline", "seed() {\n\techo 1\n}\n", "seed() {\n\techo 1\n}\n#toy:testing", true},
		{"in a function", "seed() {\n\techo 1\n}\n", "seed() {\n#toy:testing\n\techo 1\n}\n", true},
		{"in a function a later one of its name overwrites", "seed() {\n\techo 1\n}\n", "seed() {\n#toy:testing\n}\nseed() {\n\techo 1\n}\n", true}, // roborev 2692
		{"another comment in a function", "seed() {\n\techo 1\n}\n", "seed() {\n#toy:test\n\techo 1\n}\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			was, err1 := Toy{}.Shape([]byte(tc.src))
			is, err2 := Toy{}.Shape([]byte(tc.with))
			differs := was.Skeleton != is.Skeleton || was.Funcs["seed"].Body != is.Funcs["seed"].Body
			if err1 != nil || err2 != nil || differs != tc.differs {
				t.Errorf("shapes %+v and %+v (%v, %v): differ %v, want %v", was, is, err1, err2, differs, tc.differs)
			}
		})
	}
}
