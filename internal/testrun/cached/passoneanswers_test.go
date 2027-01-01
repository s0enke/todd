package cached

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// passOneQ asks for the answer of function add of package calc in c's root.
func passOneQ(c Check) testrun.PassOneQ {
	return testrun.PassOneQ{
		Root: c.Root, View: &testrun.View{Without: isTest},
		Package: "calc", Function: "add", IDs: "test_add=1\n", Run: []string{"run", "add"}, Code: []string{"code"},
	}
}

// The answer of a function is kept under a key that is a contract with the
// stores on disk (#1596): it is spelled here as the stores in use hold it. A
// confirmation run takes it too, as its caller decides what it says. Another
// root's tree (#1295) takes none and keeps none. No line is logged: only the
// caller knows whether the answer still holds.
func TestAnswersOfPassOne(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.PassOneQ)
		stored string
		want   testrun.PassOneA
		after  string
	}{
		{"stored", nil, "old", testrun.PassOneA{Bytes: []byte("old"), Whose: savedby.Own}, "new"},
		{"none stored", nil, "", testrun.PassOneA{}, "new"},
		{"a confirmation run", func(c *Check, _ *testrun.PassOneQ) { c.Confirm = true }, "old", testrun.PassOneA{Bytes: []byte("old"), Whose: savedby.Own}, "new"},
		{"another root", func(_ *Check, q *testrun.PassOneQ) { q.Root = "/other" }, "old", testrun.PassOneA{}, "old"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			store, key := c.Store(), argv("detection map, pass one", "calc", "add", "test_add=1\n", "run", "add", "code")
			if tc.stored != "" {
				store.PutReport(nil, key, []byte(tc.stored))
			}
			q := passOneQ(c)
			if tc.change != nil {
				tc.change(&c, &q)
			}
			a := NewAnswers(c)

			got := a.PassOne(q)
			a.KeepPassOne(q, []byte("new"))

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("answer %+v; want %+v", got, tc.want)
			}
			if b, _, _ := store.ReportFrom(nil, key); string(b) != tc.after {
				t.Errorf("stored %q; want %q", b, tc.after)
			}
			if len(*lines) > 0 {
				t.Errorf("lines %q; want none", *lines)
			}
		})
	}
}

// Without a store there is no answer.
func TestAnswersOfPassOneWithoutAStore(t *testing.T) {
	t.Parallel()
	c, _ := checkOf(t)
	c.Store = func() *outcomes.Check { return nil }
	a := NewAnswers(c)

	a.KeepPassOne(passOneQ(c), []byte("new"))

	if got := a.PassOne(passOneQ(c)); got.Bytes != nil {
		t.Errorf("answer %q; want none", got.Bytes)
	}
}

// An answer outlives an edit of a file that its view leaves out, and no other
// edit. Two views of one function that leave out different files give different
// keys.
func TestAnswersOfPassOneSeeTheFilesOfTheView(t *testing.T) {
	t.Parallel()
	c, _ := checkOf(t)
	a := NewAnswers(c)
	tests := passOneQ(c)
	a.KeepPassOne(tests, []byte("kept"))

	code := tests
	code.View = &testrun.View{Without: func(path string) bool { return path == "calc.toy" }}
	aTest, anEdit := tests, tests
	aTest.Files = map[string]string{"calc.test": "2"}
	anEdit.Files = map[string]string{"calc.toy": "sub\n"}
	for name, tc := range map[string]struct {
		q    testrun.PassOneQ
		want string
	}{
		"another test":     {aTest, "kept"},
		"an edit of code":  {anEdit, ""},
		"without the code": {code, ""},
	} {
		if got := a.PassOne(tc.q); string(got.Bytes) != tc.want {
			t.Errorf("%s: answer %q; want %q", name, got.Bytes, tc.want)
		}
	}
}

// The name of a question is what its key says of the function and its run: the
// lines on the answer carry it. It leaves the question's own run as it is.
func TestNameOfPassOneQ(t *testing.T) {
	t.Parallel()
	q := testrun.PassOneQ{Package: "calc", Function: "add", IDs: "ids", Run: []string{"run", "add"}, Code: []string{"code"}}

	if got, want := q.Name(), []string{"detection map, pass one", "calc", "add", "ids", "run", "add"}; !reflect.DeepEqual(got, want) {
		t.Errorf("name %q; want %q", got, want)
	}
}
