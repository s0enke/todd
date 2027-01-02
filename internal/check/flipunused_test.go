package check

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// flipToy is toy with a flip analysis (#1054): an edit whose text has "more"
// gives the old type "fake" a method, and the command appends to $TODD_FLIP_MARKER
// (so a test sees whether the analysis ran) and prints the configured verdict.
type flipToy struct {
	toy.Toy
	verdict string // "noflip" proves no interface, anything else is a flip
}

func (flipToy) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	if bytes.Contains(new, []byte("more")) {
		return lang.TestFileEdit{Decls: []string{"fake"}, Methoded: map[string][]string{"fake": {"more"}}}, nil
	}
	return lang.TestFileEdit{}, nil
}

func (f flipToy) FlipCommand(dir string, methods map[string][]string) *lang.Analysis {
	return &lang.Analysis{
		Files: map[string][]byte{".verdicts": []byte(`{"fake":"` + f.verdict + `"}`)},
		Argv:  []string{"sh", "-c", `echo ran >> "$TODD_FLIP_MARKER"; cat .verdicts`},
	}
}

func (flipToy) ParseFlips(stdout []byte) (map[string]bool, error) {
	var v map[string]string
	_ = json.Unmarshal(stdout, &v)
	out := map[string]bool{}
	for name, verdict := range v {
		if verdict == "noflip" {
			out[name] = true
		}
	}
	return out, nil
}

// methodedToy reports a method-only edit but has no flip analysis, so the fold
// cannot run and the edit stays judged.
type methodedToy struct{ toy.Toy }

func (methodedToy) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	return lang.TestFileEdit{Decls: []string{"fake"}, Methoded: map[string][]string{"fake": {"more"}}}, nil
}

// judgeEdit runs the flip analysis over a method-only test edit and folds the
// types it proves gain no interface into an unused addition (#1054). A method
// the analysis proves not to flip, that no test names, is allowed at once; a
// real flip stays judged; an edit that gives no old type a method does not run
// the analysis; a language without the analysis folds nothing.
func TestFlipFold(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for _, tc := range []struct {
		name   string
		lang   lang.Language
		edit   string
		folded bool
		ran    bool // the flip analysis ran
	}{
		{"a method proven not to flip", flipToy{verdict: "noflip"}, tests + "more() {\n\t:\n}\n", true, true},
		{"a real flip stays judged", flipToy{verdict: "flip"}, tests + "more() {\n\t:\n}\n", false, true},
		{"no method does not run the analysis", flipToy{verdict: "noflip"}, tests + "near() {\n\t:\n}\n", false, false},
		{"no analysis folds nothing", methodedToy{}, tests + "more() {\n\t:\n}\n", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("TODD_EXEC", "") // the flip analysis runs on the host
			marker := filepath.Join(t.TempDir(), "flip-ran")
			t.Setenv("TODD_FLIP_MARKER", marker)
			files := map[string]string{"calc.toy": calc, "calc_test.toy": tests}
			root := fixture.Committed(t, files)
			r, _ := base.Next(tc.lang, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, r); err != nil {
				t.Fatal(err)
			}
			conf := runner.LoadConfig()

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, tc.lang, conf, root, "calc_test.toy", tc.edit)

			folded := got.Verdict == "allow" && got.Cause == "unused-addition"
			if folded != tc.folded {
				t.Errorf("got %s %q (reason %q); folded=%v, want folded=%v", got.Verdict, got.Cause, got.Reason, folded, tc.folded)
			}
			data, _ := os.ReadFile(marker)
			if ran := len(data) > 0; ran != tc.ran {
				t.Errorf("flip analysis ran=%v, want ran=%v", ran, tc.ran)
			}
		})
	}
}
