package toy

import "testing"

// Mentions takes a name as a whole word: underscores and digits are part
// of a word, so $slack_max and $slack2 do not name slack (#784).
func TestMentionsWholeWords(t *testing.T) {
	files := map[string][]byte{"calc_test.toy": []byte("test_max() {\n\t[ -z \"$slack_max\" ]\n}\ntest_two() {\n\t[ -z \"$slack2\" ]\n}\n")}

	tests, _, whole, err := Toy{}.Mentions(files, []string{"slack"})

	if err != nil || whole || len(tests) != 0 {
		t.Errorf("Mentions = %v, whole %v, %v; want none", tests, whole, err)
	}
}
