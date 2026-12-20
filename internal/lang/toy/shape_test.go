package toy

import (
	"maps"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A toy function is a line "name() {" up to the next line "}". A test is a
// function whose name starts with test_. Outside functions, a line starting
// with "#" is a comment, no code. Everything else is the skeleton.
const parsed = "# calc\nadd() {\n\techo $(($1 + $2))\n}\nX=1\nhelper() {\n\t:\n}\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\nY=2\n"

func TestShape(t *testing.T) {
	got, err := Toy{}.Shape([]byte(parsed))

	want := lang.Shape{Skeleton: "X=1\nY=2\n", Funcs: map[string]lang.Func{
		"add":      {Body: "add() {\n\techo $(($1 + $2))\n}\n", Layout: "0 1 2", From: 2, To: 4},
		"helper":   {Body: "helper() {\n\t:\n}\n", Layout: "0 1 2", From: 6, To: 8},
		"test_add": {Body: "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", Layout: "0 1 2", From: 9, To: 11},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v (%v), want %+v", got, err, want)
	}
}

func TestTests(t *testing.T) {
	got, err := Toy{}.Tests([]byte(parsed))

	want := map[string]string{"test_add": "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got %q (%v), want %q", got, err, want)
	}
}

func TestNonTests(t *testing.T) {
	got, err := Toy{}.NonTests([]byte(parsed))

	want := "add() {\n\techo $(($1 + $2))\n}\nX=1\nhelper() {\n\t:\n}\nY=2\n"
	if err != nil || got != want {
		t.Errorf("got %q (%v), want %q", got, err, want)
	}
}
