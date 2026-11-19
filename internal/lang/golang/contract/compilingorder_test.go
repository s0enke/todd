package contract

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A method added to each implementation before the interface compiles at
// every step (parallel change, #787): with a failing test, Parse reads each
// tree as red, never compile-error. The core's verdict for a production
// edit red to red is red/committed-red-stays-red's on toy.
func TestCompilingOrderStaysRed(t *testing.T) {
	const (
		square = "func (q Square) Area() int { return q.S * q.S }\n"
		rect   = "func (r Rect) Area() int { return r.W * r.H }\n"
		iface  = "type Shape interface {\n\tArea() int\n}\n"
	)
	shape := func(iface, square, rect string) string {
		return "package calc\n\n" + iface + "\ntype Square struct{ S int }\n\n" + square + "\ntype Rect struct{ W, H int }\n\n" + rect + "\nvar _ Shape = Square{}\nvar _ Shape = Rect{}\n"
	}
	squarePerimeter := square + "\nfunc (q Square) Perimeter() int { return 4 * q.S }\n"
	rectPerimeter := rect + "\nfunc (r Rect) Perimeter() int { return 2 * (r.W + r.H) }\n"
	for _, c := range []struct{ step, shape string }{
		{"the failing test", shape(iface, square, rect)},
		{"the first implementation", shape(iface, squarePerimeter, rect)},
		{"the second implementation", shape(iface, squarePerimeter, rectPerimeter)},
		{"the interface", shape("type Shape interface {\n\tArea() int\n\tPerimeter() int\n}\n", squarePerimeter, rectPerimeter)},
	} {
		dir := t.TempDir()
		for name, content := range map[string]string{
			"go.mod":       "module example.com/calc\n\ngo 1.24\n",
			"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
			"sub.go":       "package calc\n\nfunc Sub(a, b int) int { return 0 }\n",
			"shape.go":     c.shape,
			"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
		} {
			write(t, filepath.Join(dir, name), content)
		}
		e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}

		out, _, _, err := e.Run(dir, 5*time.Minute, golang.Go{}.TestCommand(time.Minute))
		if err != nil {
			t.Fatal(err)
		}

		if r, cause := (golang.Go{}).Parse(out); r != lang.Red || cause != "" {
			t.Errorf("after %s: got %v %q (%s), want red", c.step, r, cause, out)
		}
	}
}
