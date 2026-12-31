package langtest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// readsRow is a row whose step makes a mutant of p read q/q.toy. The test of q
// reads that file as text.
func readsRow(reads map[string][]string) Row {
	return Row{
		Name: "s/step1", Want: "green", Reads: reads,
		Files: map[string]string{
			"p/own.txt":    "mild\n",
			"p/p.toy":      "word() {\n\techo hi\n}\n",
			"p/p_test.toy": ". ./p/p.toy\ntest_word() {\n\t[ -n \"$(word)\" ]\n}\n",
			"q/q.toy":      "limit() {\n\techo 5\n}\n",
			"q/q_test.toy": "test_limit() {\n\tgrep -q 5 q/q.toy\n}\n",
		},
		Step: corpus.Change{File: "p/p.toy", Write: "word() {\n\town=p/own.txt\n\tcat \"${own:-q/q.toy}\"\n}\n"},
	}
}

// What the tests of one package read says nothing about the mutants of another
// (#2197): a file that the test of q reads is still one that only a mutant of
// p reads.
func TestCheckReadsKeepsPackagesApart(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	r := readsRow(map[string][]string{"p": {"q/q.toy"}, "q": {}})
	if err := r.checkReads(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}

// The check has a dir of its own (#2197): a test file that an earlier check
// left in the dir of the row, one that does not tell what it read, takes no
// part.
func TestCheckReadsTakesADirOfItsOwn(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "p"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "p", "old_test.toy"), []byte("test_old() {\n\tcat < p/own.txt\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := readsRow(map[string][]string{"p": {"q/q.toy"}})
	if err := r.checkReads(toy.Toy{}, dir, nil); err != nil {
		t.Error(err)
	}
}

// A removed mutant needs no record, but the mutant after it does (#2197).
func TestCheckReadsAfterARemovedMutant(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	r := readsRow(map[string][]string{"p": {}})
	err := r.checkReads(helped{removed: "p/p.toy:2", untold: "p/p.toy:3"}, t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "no record of the mutant p/p.toy:3") {
		t.Errorf("got %v, want no record of p/p.toy:3", err)
	}
}

// unsure is toy whose mutation report has one more mutant, whose run told
// nothing.
type unsure struct{ toy.Toy }

func (unsure) ParseUnconfirmed([]byte) ([]lang.Mutant, error) {
	return []lang.Mutant{{ID: "p/p.toy:9"}}, nil
}

// A mutant whose run told nothing, for example after a time limit, has no
// record, so the check fails (#2197).
func TestCheckReadsOfAnUnconfirmedMutant(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	r := readsRow(map[string][]string{"p": {"q/q.toy"}})
	if err := r.checkReads(unsure{}, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "no record of the mutant p/p.toy:9") {
		t.Errorf("got %v, want no record of p/p.toy:9", err)
	}
}

// badListing is helped whose listing of the mutants does not parse. The report
// of its helper does: only that one has records of reads.
type badListing struct{ helped }

func (b badListing) ParseMutation(report []byte) ([]lang.Mutant, error) {
	mutants, err := b.helped.ParseMutation(report)
	if !strings.Contains(string(report), "reads ") {
		err = errors.Join(err, errors.New("bad listing"))
	}
	return mutants, err
}

// A listing that does not parse fails the check, also when the report of the
// helper parses (#2197).
func TestCheckReadsOfABadListing(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	r := readsRow(map[string][]string{"p": {"q/q.toy"}})
	if err := r.checkReads(badListing{}, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "bad listing") {
		t.Errorf("got %v, want bad listing", err)
	}
}
