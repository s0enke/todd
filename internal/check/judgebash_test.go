package check

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// bracketsJudged are the events of the judged Bash calls in heard, without
// the time that each took; one that took no time fails t.
func bracketsJudged(t *testing.T, heard *domaineventtest.Memory) []domainevent.BashBracketJudged {
	t.Helper()
	judged := eventsOf[domainevent.BashBracketJudged](heard)
	for i := range judged {
		if judged[i].Took <= 0 {
			t.Errorf("event %+v, want the time it took", judged[i])
		}
		judged[i].Took = 0
	}
	return judged
}

// judgeBashRun is a green toy project with a last green and its store, the
// snapshot of call "call" taken, then change run as the call's command.
func judgeBashRun(t *testing.T, change func(root string)) git.Store {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := fixture.Committed(t, bashWriteFiles)
	r, _ := base.Next(toy.Toy{}, base.Record{}, bashWriteFiles, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	s := git.Store{Root: root, Dir: t.TempDir()}
	if err := s.Snapshot("call"); err != nil {
		t.Fatal(err)
	}
	change(root)
	return s
}

// A Bash call that adds a failing test is judged as a Write of it (#1545):
// allowed red on the write route, kept, and the listener hears the check's end.
func TestJudgeBashOfARedTestIsAllowedAsAWrite(t *testing.T) {
	red := bashWriteFiles["calc_test.toy"] + "test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n"
	s := judgeBashRun(t, func(root string) { fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), red) })
	conf := runner.LoadConfig()
	heard := hear(&conf)

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, s.Root, s, "call")

	if got.Route != "write" || got.Verdict.Verdict != "allow" || got.Verdict.Cause != "red" || got.Reason != "" {
		t.Errorf("got route %q, %s %q, put back %q; want write, allow red, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	if ended := eventsOf[domainevent.CheckEnded](heard); len(ended) != 1 {
		t.Errorf("ends of a check %v, want one", ended)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc_test.toy")); string(b) != red {
		t.Errorf("calc_test.toy = %q, want the call's content", b)
	}
}

// A call that changes two code files keeps the tree check's rule (#1469):
// on a green tree, comments only, the tree check keeps it.
func TestJudgeBashOfTwoFilesTakesTheTreeRoute(t *testing.T) {
	s := judgeBashRun(t, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"# a note\n")
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"# a note\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "tree" || got.Verdict.Verdict != "allow" || got.Verdict.Cause != "code-unchanged" || got.Reason != "" {
		t.Errorf("got route %q, %s %q, put back %q; want tree, allow code-unchanged, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc.toy")); string(b) != bashWriteFiles["calc.toy"]+"# a note\n" {
		t.Errorf("calc.toy = %q, want the call's content", b)
	}
}

// A write the check denies goes back with the check's cause and reason
// (#1545): here code with no failing test for it.
func TestJudgeBashOfADeniedWritePutsItBackWithItsCause(t *testing.T) {
	s := judgeBashRun(t, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"sub() {\n\techo $(($1 - $2))\n}\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if want := "untested-change: calc.toy put back: " + got.Verdict.Reason; got.Route != "write" || got.Verdict.Cause != "untested-change" || got.Verdict.Reason == "" || got.Reason != want {
		t.Errorf("got route %q, %s %q, put back %q; want write, deny untested-change, put back %q", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason, want)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc.toy")); string(b) != bashWriteFiles["calc.toy"] {
		t.Errorf("calc.toy = %q, want it put back", b)
	}
}

// A write whose check can't make its temp dir goes back as a todd-error: the
// call has run, so a panic would leave its change unjudged on disk.
func TestJudgeBashOfAWriteWithoutATempDirIsPutBack(t *testing.T) {
	s := judgeBashRun(t, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n")
	})
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "write" || !strings.HasPrefix(got.Reason, "todd-error: calc_test.toy put back: ") {
		t.Errorf("got route %q, put back %q; want write, a todd-error naming calc_test.toy", got.Route, got.Reason)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc_test.toy")); string(b) != bashWriteFiles["calc_test.toy"] {
		t.Errorf("calc_test.toy = %q, want it put back", b)
	}
}

// A write that leaves the code as it is needs no run, so it stays without a
// temp dir too (#1887).
func TestJudgeBashOfACodeUnchangedWriteStaysWithoutATempDir(t *testing.T) {
	noted := bashWriteFiles["calc.toy"] + "# a note\n"
	s := judgeBashRun(t, func(root string) { fixture.WriteFile(t, filepath.Join(root, "calc.toy"), noted) })
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "write" || got.Verdict.Cause != "code-unchanged" || got.Reason != "" {
		t.Errorf("got route %q, %s %q, put back %q; want write, allow code-unchanged, kept", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root, "calc.toy")); string(b) != noted {
		t.Errorf("calc.toy = %q, want the change kept", b)
	}
}

// A call that changed code emits one domain event: its route, its files by kind,
// and what became of it; a call that changed none emits none.
func TestJudgeBashEmitsTheBracket(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change map[string]string
		want   []domainevent.BashBracketJudged
	}{
		{name: "write", change: map[string]string{"calc_test.toy": bashWriteFiles["calc_test.toy"] + "test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n"},
			want: []domainevent.BashBracketJudged{{Route: "write", Production: 0, Test: 1, GreenBefore: false, RefsMoved: false, PutBack: false}}},
		{name: "tree", change: map[string]string{"calc.toy": bashWriteFiles["calc.toy"] + "# a note\n", "calc_test.toy": bashWriteFiles["calc_test.toy"] + "# a note\n"},
			want: []domainevent.BashBracketJudged{{Route: "tree", Production: 1, Test: 1, GreenBefore: true, RefsMoved: false, PutBack: false}}},
		{name: "put back", change: map[string]string{"calc.toy": bashWriteFiles["calc.toy"] + "sub() {\n\techo $(($1 - $2))\n}\n"},
			want: []domainevent.BashBracketJudged{{Route: "write", Production: 1, Test: 0, GreenBefore: false, RefsMoved: false, PutBack: true}}},
		{name: "no code", change: map[string]string{"notes.txt": "a note\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := judgeBashRun(t, func(root string) {
				for name, content := range tc.change {
					fixture.WriteFile(t, filepath.Join(root, name), content)
				}
			})
			conf := runner.LoadConfig()
			heard := hear(&conf)

			b := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, s.Root, s, "call")

			if tc.want == nil && (b.Route != "" || b.Reason != "") { // a todd-error tells no domain event either
				t.Errorf("got route %q, put back %q; want neither for a call that changed no code", b.Route, b.Reason)
			}
			if got := bracketsJudged(t, heard); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got the events %+v, want %+v", got, tc.want)
			}
		})
	}
}

// A call todd can't compare is a todd-error: here one with no snapshot.
func TestJudgeBashOfACallItCantCompareIsAToddError(t *testing.T) {
	s := judgeBashRun(t, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"# a note\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "no-such-call")

	if !strings.HasPrefix(got.Reason, "todd-error: todd could not compare the tree after the Bash call (") {
		t.Errorf("put back %q, want a todd-error that the call can't be compared", got.Reason)
	}
}

// A two-file call whose tree check fails goes back as a todd-error
// (roborev 1711): here a config with a timeout that is no duration.
func TestJudgeBashOfTwoFilesTheTreeCheckCantJudgeIsAToddError(t *testing.T) {
	s := judgeBashRun(t, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"# a note\n")
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"# a note\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=soon"}), s.Root, s, "call")

	if got.Route != "tree" || !strings.HasPrefix(got.Reason, "todd-error: ") {
		t.Errorf("got route %q, %s %q, put back %q; want tree, a todd-error", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	for _, name := range []string{"calc.toy", "calc_test.toy"} {
		if b, _ := os.ReadFile(filepath.Join(s.Root, name)); string(b) != bashWriteFiles[name] {
			t.Errorf("%s = %q, want it put back", name, b)
		}
	}
}

// A two-file call the tree check denies goes back (#1469): here a test
// and code bundle that leaves a test failing.
func TestJudgeBashOfTwoFilesTheTreeCheckDeniesPutsThemBack(t *testing.T) {
	s := judgeBashRun(t, func(root string) {
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), bashWriteFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(sub 5 3)\" = 3 ]\n}\n")
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), bashWriteFiles["calc.toy"]+"sub() {\n\techo $(($1 - $2))\n}\n")
	})

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), s.Root, s, "call")

	if got.Route != "tree" || got.Verdict.Verdict != "deny" || !strings.HasPrefix(got.Reason, "bash-put-back: ") {
		t.Errorf("got route %q, %s %q, put back %q; want tree, deny, bash-put-back", got.Route, got.Verdict.Verdict, got.Verdict.Cause, got.Reason)
	}
	for _, name := range []string{"calc.toy", "calc_test.toy"} {
		if b, _ := os.ReadFile(filepath.Join(s.Root, name)); string(b) != bashWriteFiles[name] {
			t.Errorf("%s = %q, want it put back", name, b)
		}
	}
}
