package check

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// unlistable is a port whose lists of the changes all fail, each with the
// name of its question and the root it was asked about.
type unlistable struct{ vcs.VCS }

func (unlistable) Changed(root, _ string) ([]string, error) {
	return nil, errors.New("Changed " + root)
}

func (unlistable) ChangedIn(root, _, _, _ string) ([]string, error) {
	return nil, errors.New("ChangedIn " + root)
}

// The first error of a list of the changes in the judged tree is the verdict,
// whichever question met it (#2161).
func TestWatchedKeepsTheFirstError(t *testing.T) {
	changed := func(w watched) error { _, err := w.Changed("/judged", "HEAD"); return err }
	changedIn := func(w watched) error { _, err := w.ChangedIn("/judged", "HEAD", "tree", "dir"); return err }
	for name, asks := range map[string][]func(watched) error{
		"Changed":   {changed, changedIn},
		"ChangedIn": {changedIn, changed},
	} {
		w := watch(unlistable{}, "/judged")
		for _, ask := range asks {
			if ask(w) == nil {
				t.Errorf("%s first: the caller got no error", name)
			}
		}

		got := sure(w, judge.Allow("green"))

		if got.Cause != "todd-error" || !strings.Contains(got.Reason, "("+name+" /judged)") || !strings.Contains(got.Reason, "run the same step again") {
			t.Errorf("%s first: got %+v, want a todd-error with its message and the way out", name, got)
		}
		if got.Verdict != "deny" {
			t.Errorf("%s first: got %s, want deny", name, got.Verdict)
		}
		if again := w.or(judge.Denied("red", "")); again != got {
			t.Errorf("%s first: at the end got %+v, want %+v", name, again, got)
		}
	}
}

// The copy of the base is in no repository: a failed question about it says
// nothing about the judged tree (#2161).
func TestWatchedLeavesOutTheCopyOfTheBase(t *testing.T) {
	w := watch(unlistable{}, "/judged")
	if _, err := w.Changed("/copy", "HEAD"); err == nil {
		t.Error("the caller of Changed got no error")
	}
	if _, err := w.ChangedIn("/copy", "HEAD", "tree", "dir"); err == nil {
		t.Error("the caller of ChangedIn got no error")
	}

	if got, want := sure(w, judge.Allow("green")), judge.Allow("green"); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The failed list can be what led to another todd-error, such as a mutant that
// todd could not apply: the reason is the first cause (#2161).
func TestWatchedReplacesALaterToddError(t *testing.T) {
	w := watch(unlistable{}, "/judged")
	_, _ = w.Changed("/judged", "HEAD")

	got := sure(w, judge.Denied("todd-error", "todd could not apply the mutant"))

	if want := unlisted(errors.New("Changed /judged")); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The check of an edit has no wrapper: its verdict stays (#2161).
func TestSureKeepsTheVerdictOfAnEdit(t *testing.T) {
	if got, want := sure(unlistable{}, judge.Allow("green")), judge.Allow("green"); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A step that ends in the todd-error of a failed list keeps the skip base:
// the same step again needs it (#2161).
func TestSkipBaseStaysAfterAFailedList(t *testing.T) {
	root := withSkipBase(t)
	w := watch(git.Adapter{}, root)
	failed := w
	failed.VCS = unlistable{}
	_, _ = failed.Changed(root, "HEAD")

	got := sinceSkipBase(runwire.Kept, w, toy.Toy{}, skipBaseConfig(), root, nil, addPasses, false, judge.Allow("green"))

	if got.Cause != "todd-error" {
		t.Errorf("got %+v, want a todd-error", got)
	}
	if _, ok := base.SkipBase(root); !ok {
		t.Error("the skip base is gone")
	}
}
