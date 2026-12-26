package golang

import "testing"

// Of two init functions with the same code in two files, each one's own
// import is in every id (#1055): the same name is another package there.
func TestReachTestIDsInitsWithTheSameCode(t *testing.T) {
	srcs := func(second string) map[string]string {
		return map[string]string{
			"p/a_test.go": `package p

import (
	"testing"
	"x/one/fixture"
)

func init() { fixture.Setup() }

func TestA(t *testing.T) { _ = 1 }

func TestB(t *testing.T) { _ = 2 }
`,
			"p/b_test.go": `package p

import "` + second + `"

func init() { fixture.Setup() }
`,
		}
	}
	all := []string{"TestA", "TestB"}
	was := reachIDs(t, srcs("x/two/fixture"), testIDFixture)
	reachChanged(t, was, reachIDs(t, srcs("x/three/fixture"), testIDFixture), all, all)
}

// Of a helper that two build variants declare with the same code, each
// file's import is in the ids of the tests that reach it (#2011).
func TestReachTestIDsVariantsWithTheSameCode(t *testing.T) {
	srcs := func(unix, windows string) map[string]string {
		return map[string]string{
			"p/a_unix_test.go": `//go:build unix

package p

import sys "` + unix + `"

func open() { sys.Open() }
`,
			"p/a_windows_test.go": `package p

import sys "` + windows + `"

func open() { sys.Open() }
`,
			"p/open_test.go": `package p

import "testing"

func TestOpen(t *testing.T) { open() }

func TestNone(t *testing.T) {}
`,
		}
	}
	all := []string{"TestOpen", "TestNone"}
	was := reachIDs(t, srcs("p/unix", "p/windows"), testIDFixture)
	reachChanged(t, was, reachIDs(t, srcs("p/changed", "p/windows"), testIDFixture), all, []string{"TestOpen"})
	reachChanged(t, was, reachIDs(t, srcs("p/unix", "p/changed"), testIDFixture), all, []string{"TestOpen"})
}
