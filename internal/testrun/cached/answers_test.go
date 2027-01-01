package cached

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// The tests that do not detect a mutant are kept under a key that is a contract
// with the stores on disk (#1596): it is spelled here as the stores in use hold
// it. A confirmation run (Q89) takes none and keeps its own. Another root's
// tree (#1295) takes none and keeps none.
func TestAnswersOfPassTwo(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.PassTwoQ)
		stored string
		want   []string
		after  string
		lines  []string
	}{
		{"stored", nil, `["a"]`, []string{"a"}, `["a","b"]`, []string{"store hit [store map pass two file calc.toy mutant m own_clone 1]"}},
		{"none stored", nil, "", nil, `["a","b"]`, []string{"store miss [store map pass two file calc.toy mutant m]"}},
		{"a confirmation run", func(c *Check, _ *testrun.PassTwoQ) { c.Confirm = true }, `["a"]`, nil, `["a","b"]`, nil},
		{"another root", func(_ *Check, q *testrun.PassTwoQ) { q.Root = "/other" }, `["a"]`, nil, `["a"]`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			store, key := c.Store(), argv("detection map, pass two", "calc.toy", "m")
			if tc.stored != "" {
				store.PutReport(nil, key, []byte(tc.stored))
			}
			q := testrun.PassTwoQ{Root: c.Root, View: &testrun.View{Without: isTest}, File: "calc.toy", Mutant: "m"}
			if tc.change != nil {
				tc.change(&c, &q)
			}
			a := NewAnswers(c)

			got := a.PassTwo(q)
			a.KeepPassTwo(q, []string{"a", "b"})

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("answer %q; want %q", got, tc.want)
			}
			if b, _, _ := store.ReportFrom(nil, key); string(b) != tc.after {
				t.Errorf("stored %q; want %q", b, tc.after)
			}
			if !reflect.DeepEqual(*lines, tc.lines) {
				t.Errorf("lines %q; want %q", *lines, tc.lines)
			}
		})
	}
}

// The tree of another root (#1295) has no answer in a view that the check's own
// root has one in, and it does not replace that one.
func TestAnswersOfAViewAreOfTheChecksRoot(t *testing.T) {
	t.Parallel()
	c, _ := checkOf(t)
	a := NewAnswers(c)
	own := testrun.PassTwoQ{Root: c.Root, View: &testrun.View{Without: isTest}, File: "calc.toy", Mutant: "m"}
	other := own
	other.Root = "/other"
	a.KeepPassTwo(own, []string{"a"})

	a.KeepPassTwo(other, []string{"b"})

	if got := a.PassTwo(other); got != nil {
		t.Errorf("another root has the answer %q; want none", got)
	}
	if got, want := a.PassTwo(own), []string{"a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("answer %q; want %q", got, want)
	}
}

// Without a store there is no answer, and no line says that one was missed.
func TestAnswersWithoutAStore(t *testing.T) {
	t.Parallel()
	c, lines := checkOf(t)
	c.Store = func() *outcomes.Check { return nil }
	a := NewAnswers(c)
	q := testrun.PassTwoQ{Root: c.Root, View: &testrun.View{Without: isTest}, File: "calc.toy", Mutant: "m"}

	a.KeepPassTwo(q, []string{"a"})

	if got := a.PassTwo(q); got != nil || len(*lines) > 0 {
		t.Errorf("answer %q, lines %q; want none", got, *lines)
	}
}

// An answer outlives an edit of a file that its view leaves out, and no other
// edit. Two views that leave out different files give different keys. The
// files of the caller stay as they are.
func TestAnswersSeeTheFilesOfTheView(t *testing.T) {
	t.Parallel()
	c, _ := checkOf(t)
	a := NewAnswers(c)
	tests := &testrun.View{Without: isTest}
	code := &testrun.View{Without: func(path string) bool { return path == "calc.toy" }}
	q := func(view *testrun.View, files map[string]string) testrun.PassTwoQ {
		return testrun.PassTwoQ{Root: c.Root, Files: files, View: view, File: "calc.toy", Mutant: "m"}
	}
	files := map[string]string{"calc.test": "1"}

	a.KeepPassTwo(q(tests, files), []string{"a"})

	if want := map[string]string{"calc.test": "1"}; !reflect.DeepEqual(files, want) {
		t.Errorf("the files are %q; want %q", files, want)
	}
	for _, tc := range []struct {
		name string
		q    testrun.PassTwoQ
		want []string
	}{
		{"another test", q(tests, map[string]string{"calc.test": "2"}), []string{"a"}},
		{"an edit of code", q(tests, map[string]string{"calc.toy": "sub\n"}), nil},
		{"without the code", q(code, nil), nil},
	} {
		if got := a.PassTwo(tc.q); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: answer %q; want %q", tc.name, got, tc.want)
		}
	}
}

// A view is made once: the questions of one view share its tree, so its rule
// sees each file of the root one time.
func TestAnswersMakeAViewOnce(t *testing.T) {
	t.Parallel()
	c, _ := checkOf(t)
	a := NewAnswers(c)
	seen := map[string]int{}
	view := &testrun.View{Without: func(path string) bool { seen[path]++; return false }}

	for _, mutant := range []string{"m", "n"} {
		a.PassTwo(testrun.PassTwoQ{Root: c.Root, View: view, File: "calc.toy", Mutant: mutant})
	}

	if want := map[string]int{"calc.toy": 1}; !reflect.DeepEqual(seen, want) {
		t.Errorf("the rule saw %v; want %v", seen, want)
	}
}
