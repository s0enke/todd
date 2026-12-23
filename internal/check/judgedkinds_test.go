package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// failingListing is toy whose dependency listing exits 3.
type failingListing struct{ toy.Toy }

func (failingListing) DepsCommand() []string { return []string{"sh", "-c", "exit 3"} }

func (k failingListing) WithTestPackages(dirs []string) lang.Language {
	return failingListing{k.Toy.WithTestPackages(dirs).(toy.Toy)}
}

// A file is test code only if the listing of the judged tree and the last
// green both mark its dir (Q104, #1684). A copy or listing that fails is a
// todd-error: the kind is unknown (Q128).
func TestJudgedKindsTakesADirBothTreesMark(t *testing.T) {
	const helper = "#toy:testing\nseed() {\n\techo 1\n}\n"
	for _, tc := range []struct {
		name      string
		l         lang.Language
		edit      string   // fixture/fixture.toy in the judged tree
		lastGreen []string // what the last green marks
		problem   string   // of the last green's fact
		want      lang.Kind
		wantErr   string // part of the problem; "" none
		asked     bool   // the last green's fact asked for
	}{
		{"both mark it", toy.Toy{}, helper, []string{"fixture"}, "", lang.Test, "", true},
		{"only the judged tree marks it", toy.Toy{}, helper, nil, "", lang.Production, "", true},
		{"only the last green marks it", toy.Toy{}, "seed() {\n\techo 1\n}\n", []string{"fixture"}, "", lang.Production, "", false},
		{"the last green's fact fails", toy.Toy{}, helper, nil, "git could not list", lang.Production, "git could not list", true},
		{"the listing fails", failingListing{}, helper, []string{"fixture"}, "", lang.Production, "sh -c exit 3", false},
		{"no test packages", struct{ lang.Language }{toy.Toy{}}, helper, []string{"fixture"}, "", lang.Production, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
				"fixture/fixture.toy": "seed() {\n\techo 1\n}\n",
			})
			asked := false
			lastGreen := func() ([]string, string) {
				asked = true
				return tc.lastGreen, tc.problem
			}

			l, problem := judgedKinds(git.Adapter{}, tc.l, runner.LoadConfig(), root, map[string]string{"fixture/fixture.toy": tc.edit}, lastGreen)

			if !strings.Contains(problem, tc.wantErr) || (tc.wantErr == "") != (problem == "") {
				t.Fatalf("got problem %q, want one with %q", problem, tc.wantErr)
			}
			if asked != tc.asked {
				t.Errorf("last green's fact asked: %v, want %v", asked, tc.asked)
			}
			if problem == "" {
				if got := l.Classify("fixture/fixture.toy"); got != tc.want {
					t.Errorf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}
