// Package base keeps a project's last green (Q86, ADR 0011): the tree todd
// last found green after judging every change since the one before.
package base

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Record is a last green: every file's content hash by path (slash-separated,
// relative to the project root), and each production and test file's content
// by hash (#559), and that of each other file up to 1 MiB and valid UTF-8
// whose blob at Head is another (#1624), and the upstream base it was written on (#1254): "" with
// none. Head is the commit of HEAD at the green (#1624): "" with none, and
// in a record written before #1624. Vendor is the adapter's vendor folder,
// which a listing outside git leaves out (#1213). OffHead marks the hashes
// of the contents atHead keeps, which are of no code: File gives none of
// them for a file reached through a link now (roborev 2122).
type Record struct {
	Files    map[string]string
	Contents map[string]string
	Base     string   `json:",omitempty"`
	Head     string   `json:",omitempty"`
	Vendor   []string `json:",omitempty"`
	OffHead  []string `json:",omitempty"`
}

// Step is what a check found about the tree after its edit.
type Step struct {
	Allowed bool // the verdict allowed the edit
	Green   bool // the tests are green after it
	Judged  bool // the green gate judged every production change since the record
}

// Classifier tells a file's kind, as a language adapter does.
type Classifier interface {
	Classify(path string) lang.Kind
}

// Next is the record of files (path -> content, the tree after the edit),
// and whether it replaces r: only a step that found green after judging
// every change since r moves it. A deleted file (runner.Removed) is not in
// it (#1222).
func Next(l Classifier, r Record, files map[string]string, s Step) (Record, bool) {
	next := Record{Files: map[string]string{}, Contents: map[string]string{}, Vendor: vendorOf(l)}
	for f, content := range files {
		if content != runner.Removed {
			sum := sha256.Sum256([]byte(content))
			h := hex.EncodeToString(sum[:])
			next.Files[f] = h
			if k := l.Classify(f); k == lang.Production || k == lang.Test {
				next.Contents[h] = content
			}
		}
	}
	return next, s.Allowed && s.Green && (s.Judged || sameProduction(l, r, next))
}

// sameProduction says whether a and b hold the same production files.
func sameProduction(l Classifier, a, b Record) bool {
	for _, x := range []Record{a, b} {
		for f := range x.Files {
			if l.Classify(f) == lang.Production && a.Files[f] != b.Files[f] {
				return false
			}
		}
	}
	return true
}
