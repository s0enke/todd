package bracket

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// cause is the code a reason starts with (Q54): the text before ": ".
func cause(reason string) string {
	code, _, _ := strings.Cut(reason, ": ")
	return code
}

// A put-back reason starts with its cause code, bash-put-back (Q54).
func TestJudgePutBackCarriesItsCauseCode(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}, changed: []string{"a_test.go"}}

	for name, got := range map[string]string{
		"not green":     Judge(git.Adapter{}, editsTest, last, "/p", fixture.IsGo, tree(map[string]string{"a_test.go": "red"})),
		"no last green": Judge(git.Adapter{}, editsTest, nil, "/p", fixture.IsGo, tree(nil)),
	} {
		if cause(got) != "bash-put-back" {
			t.Errorf("%s: Judge = %q, want cause bash-put-back", name, got)
		}
	}
}

// A put-back todd can't judge is a todd-error, with no second code after it.
func TestJudgeCantTellIsOnlyATodError(t *testing.T) {
	got := Judge(git.Adapter{}, editsTest, unreadable{}, "/p", fixture.IsGo, tree(nil))

	if cause(got) != "todd-error" || strings.Contains(got, "bash-put-back") {
		t.Errorf("Judge = %q, want cause todd-error alone", got)
	}
}
