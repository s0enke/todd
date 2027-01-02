package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
)

// shownOf are the lines that a new listener keeps of events, each with the
// origin of.
func shownOf(of domainevent.Origin, events ...domainevent.Event) []string {
	s := newShownLines()
	for _, e := range events {
		s.Hear(of, e)
	}
	return untimed(s.String())
}

// untimed are the lines of a log, each from its level on, in one fixed order:
// the time before the level is another one in each run.
func untimed(log string) (lines []string) {
	for line := range strings.Lines(log) {
		_, rest, _ := strings.Cut(line, `,"level":`)
		lines = append(lines, rest)
	}
	slices.Sort(lines)
	return lines
}

// The shown lines are those of the check, each with its origin. The line of
// the bracket comes after the check and is not one of them.
func TestShownLinesLeaveOutTheBracket(t *testing.T) {
	got := shownOf(domainevent.Origin{CheckID: "c1"}, domainevent.TestsSelected{Package: "calc", Whole: "new"}, domainevent.BashBracketJudged{Route: "write"})

	want := []string{`"INFO","msg":"selection","package":"calc","whole":"new","check_id":"c1"}` + "\n"}
	if !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

// The post hook shows a Bash write's lines as the metrics file has them, but
// for the line of the bracket.
func TestBashWriteShowsTheLinesOfItsCheck(t *testing.T) {
	dir, metrics := bashProject(t)
	bashGreen(t, dir, bashFiles)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), bashFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n")
	})

	var got struct{ SystemMessage string }
	decode(t, out, &got)
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	all := untimed(string(b))
	want := slices.DeleteFunc(slices.Clone(all), func(line string) bool { return strings.Contains(line, `"msg":"bash bracket"`) })
	if len(want) != len(all)-1 || !strings.Contains(strings.Join(want, ""), `"msg":"check"`) {
		t.Fatalf("metrics file %q, want one line of the bracket and the line of the check", all)
	}
	if shown := untimed(got.SystemMessage); !slices.Equal(shown, want) {
		t.Errorf("shown lines %q, want %q", shown, want)
	}
}

// Only a write that stays shows lines: one that the check denies and a change
// on the tree route show none.
func TestBashCallThatIsNoAllowedWriteShowsNoLines(t *testing.T) {
	for name, c := range map[string]struct {
		change map[string]string
		want   string // part of the answer
	}{
		"a denied write": {
			map[string]string{"calc.toy": bashFiles["calc.toy"] + "sub() {\n\techo $(($1 - $2))\n}\n"},
			"untested-change: calc.toy put back: ",
		},
		"the tree route": {
			map[string]string{"calc.toy": bashFiles["calc.toy"] + "# a note\n", "calc_test.toy": bashFiles["calc_test.toy"] + "# a note\n"},
			"todd judged this Bash change: kept, code-unchanged",
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := bashProject(t)
			bashGreen(t, dir, bashFiles)

			out := bashCall(t, dir, "PostToolUse", func() {
				for file, content := range c.change {
					fixture.WriteFile(t, filepath.Join(dir, file), content)
				}
			})

			var got struct{ SystemMessage string }
			decode(t, out, &got)
			if !strings.Contains(out, c.want) || got.SystemMessage != "" {
				t.Errorf("answer %q, want %q and no shown lines", out, c.want)
			}
		})
	}
}
