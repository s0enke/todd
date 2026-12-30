package main

import (
	"reflect"
	"strings"
	"testing"
)

// An edit of the imports that changes what the code calls changes the bindings
// too, also when the same names come from the same packages before and after
// it: a binding says how the code writes the name (#2228).
func TestBindingsSayHowTheCodeReachesAName(t *testing.T) {
	pkg := func(name string) string {
		return "package " + name + "\n\nfunc F() int { return 1 }\n\nfunc K() int { return 2 }\n"
	}
	for _, c := range []struct{ name, before, after, code string }{
		{"a dot import beside two named imports",
			". \"m/good\"\n\tr \"m/good\"\n\ts \"m/bad\"", ". \"m/bad\"\n\tr \"m/good\"\n\ts \"m/bad\"",
			"F() + r.F() + s.F()"},
		{"two imports swapped, named as the functions",
			"F \"m/good\"\n\tK \"m/bad\"", "F \"m/bad\"\n\tK \"m/good\"",
			"F.K() + K.F()"},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := "package a\n\nimport (\n\t" + c.before + "\n)\n\nfunc Do() int { return " + c.code + " }\n"
			do := func(src string) any {
				found, err := bindings(module(t, map[string]string{"go.mod": gomod, "good/good.go": pkg("good"), "bad/bad.go": pkg("bad"), "a/a.go": src}))
				if err != nil {
					t.Fatal(err)
				}
				return found["a/a.go"]["Do"]
			}

			before, after := do(src), do(strings.Replace(src, c.before, c.after, 1))

			if reflect.DeepEqual(before, after) {
				t.Errorf("both trees give %v", before)
			}
		})
	}
}
