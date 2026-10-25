#!/bin/sh
# PoC for the green record (#136, #185 before-run): two ways to fingerprint
# "this exact tree", timed on a project, and what each one sees.
#   A: git tree hash of a temp index (git add -A; write-tree): tracked and
#      untracked files, without git-ignored ones
#   B: todd's own walk (covcache.Scan): every file but .git, hashed
#
# Usage: TODD_EXEC=... ./run.sh <empty work dir> <project dir>
# Builds B's walker through TODD_EXEC (linux/amd64), runs both here.
set -eu
work=$(cd "$1" && pwd)
mkdir -p "$work/walk"
# A copy, so git add writes no objects into the real repo.
cp -a "$2" "$work/proj"
proj=$work/proj
here=$(cd "$(dirname "$0")/../.." && pwd)
cp "$here/compose.yaml" "$work/"
printf 'module walk\n\ngo 1.24\n' >"$work/walk/go.mod"
cat >"$work/walk/main.go" <<'EOF'
// Command walk hashes every file under a dir but .git, like covcache.Scan
// plus the shadow copy's .git skip, and prints one hash of all of them.
package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	root := os.Args[1]
	files := map[string][32]byte{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		files[filepath.ToSlash(rel)] = sha256.Sum256(b)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		s := files[n]
		fmt.Fprintf(h, "%s %x\n", n, s)
	}
	fmt.Printf("%x %d files\n", h.Sum(nil), len(names))
}
EOF
(cd "$work" && $TODD_EXEC sh -c 'cd walk && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/walk . && cat /tmp/walk') >"$work/walk.bin"
chmod 755 "$work/walk.bin"

a() { (cd "$proj" && idx=$(mktemp) && rm "$idx" && GIT_INDEX_FILE=$idx git -c advice.addEmbeddedRepo=false add -A 2>/dev/null && GIT_INDEX_FILE=$idx git write-tree && GIT_INDEX_FILE=$idx git ls-files | wc -l && rm -f "$idx"); }
b() { "$work/walk.bin" "$proj"; }

for i in 1 2 3; do
	echo "A run $i:"
	s=$(date +%s%N); a | tr '\n' ' '; e=$(date +%s%N); echo " $(((e - s) / 1000000)) ms"
	echo "B run $i:"
	s=$(date +%s%N); b | tr '\n' ' '; e=$(date +%s%N); echo " $(((e - s) / 1000000)) ms"
done
