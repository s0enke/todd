#!/usr/bin/env bash
# PoC for #361 / #112: mutago --git-diff-lines in todd's shadow copy, with a
# throwaway git repo built inside the container. Every case checks one
# objection from ADR 0005 or #99. See README.md for the results.
#
# usage: run.sh [case...]   (default: all)
# EXEC: the exec prefix, run in the shadow dir (default: local docker).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
[ -n "${KEEP:-}" ] && echo "work: $work" || trap 'rm -rf "$work"' EXIT
EXEC=${EXEC:-docker run --rm -i -v .:/w -v todd-go:/go -w /w -e GOCACHE=/go/cache -e GOTOOLCHAIN=auto golang:1.26-bookworm}

# x runs script in the shadow through EXEC. The container user (root with
# local docker) owns the throwaway .git, so the host user could not remove
# the shadow afterwards: the script removes it itself.
x() { $EXEC sh -c "$1
rc=\$?; rm -rf .git; exit \$rc"; }

# todd's mutago run (internal/lang/golang/mutation.go), listing only:
# --exec=true lands every mutant under killed without running tests.
mutago='printf "json_output: true\nskip_without_test: false\nskip_with_build_tags: false\nenable_mutators: [arithmetic/assignment, arithmetic/base, arithmetic/bitwise, branch/case, branch/else, branch/if, conditional/negated, expression/comparison, expression/logical, expression/remove, loop/break, loop/condition, numbers/decrementer, numbers/incrementer, statement/remove]\n" > .todd-mutago.yaml && GOFLAGS="-trimpath $GOFLAGS" CGO_ENABLED=0 go run github.com/quality-gates/mutago/v2/cmd/mutago@v2.10.37 --config=.todd-mutago.yaml --exec=true'

# base: the in-container prelude that turns the shadow into a throwaway
# repo whose HEAD holds only the HEAD versions of the changed files
# (.todd-base/<path>), with the new files (.todd-base/.new) intent-to-add.
# No config from the image or the user is read: GIT_CONFIG_NOSYSTEM and
# GIT_CONFIG_GLOBAL=/dev/null. /w belongs to the host user, not the
# container's: safe.directory comes as env config (command-line scope).
base='export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0="*"
git init -q
(cd .todd-base && find . -type f ! -name .new) | while read -r f; do
  f=${f#./}
  git update-index --add --cacheinfo 100644 "$(git hash-object -w ".todd-base/$f")" "$f"
done
git -c user.name=todd -c user.email=todd@localhost commit -q --allow-empty -m base
[ ! -s .todd-base/.new ] || xargs git add -N -- < .todd-base/.new
rm -rf .todd-base'

# project: a module with a committed base, then the case's edit.
project() {
  local p=$work/$1
  mkdir -p "$p" && cd "$p"
  git init -q && git config user.email t@t && git config user.name t
  printf 'module example.com/p\n\ngo 1.24\n' > go.mod
  cat > calc.go <<'EOF'
package p

// Point is a point.
type Point struct {
	X int
}

func Add(a, b int) int {
	if a > 0 {
		return a + b
	}
	return b
}

func Sub(a, b int) int {
	return a - b
}

func Mul(a, b int) int {
	n := 0
	for i := 0; i < b; i++ {
		n += a
	}
	return n
}
EOF
  printf 'package p\nfunc Top(a int) int { if a > 1 { return a }; return 0 }\n' > top.go
  cat > calc_test.go <<'EOF'
package p

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 || Sub(3, 1) != 2 || Mul(2, 3) != 6 || Top(2) != 2 {
		t.Fatal("wrong")
	}
}
EOF
  git add -A && git commit -q -m base
}

# shadow: todd's shadow copy (no .git anywhere) plus .todd-base.
shadow() {
  local p=$1 s=$1.shadow
  rm -rf "$s" && mkdir -p "$s/.todd-base"
  (cd "$p" && tar --exclude=.git -cf - .) | (cd "$s" && tar xf -)
  [ -z "${COMPOSE:-}" ] || cp "$COMPOSE" "$s/" # an EXEC through docker compose
  (cd "$p" && git diff --name-only HEAD) | while read -r f; do
    [ -e "$p/$f" ] || continue # deleted: no lines to mutate
    mkdir -p "$s/.todd-base/$(dirname "$f")"
    (cd "$p" && git show "HEAD:$f") > "$s/.todd-base/$f"
  done
  (cd "$p" && git ls-files --others --exclude-standard) > "$s/.todd-base/.new"
  echo "$s"
}

# changed: file:line for every line the edit changed or added, from the
# host's git as todd reads it (cycle.ChangedLines: hunk headers).
changed() {
  (cd "$1" && git diff -U0 HEAD | awk '
    /^\+\+\+ b\// { f = substr($0, 7) }
    /^@@/ { split($3, a, ","); s = substr(a[1], 2); n = (a[2] == "" ? 1 : a[2]); for (i = 0; i < n; i++) print f ":" s + i }'
   for f in $(git ls-files --others --exclude-standard); do
     awk -v f="$f" '{ print f ":" NR }' "$f"
   done) | sort -u
}

# mutants: file:line:mutator:id of each mutant in report.json.
mutants() { jq -r '.killed[]? | "\(.mutator.originalFilePath):\(.mutator.originalStartLine):\(.mutator.mutatorName):\(.id)"' "$1" | sort; }

# compare: the reference is todd's way (mutate the whole package, keep the
# mutants on changed lines); the candidate is --git-diff-lines.
compare() {
  local name=$1 p=$work/$1 s
  s=$(shadow "$p")
  changed "$p" > "$p.lines"
  (cd "$s" && x "$mutago ." > "$p.ref.log" 2>&1; cp report.json "$p.ref.json") || true
  s=$(shadow "$p")
  (cd "$s" && x "$base
$mutago --git-diff-lines --git-diff-base=HEAD ." > "$p.cand.log" 2>&1) || true
  cp "$s/report.json" "$p.cand.json" 2>/dev/null || echo '{}' > "$p.cand.json"
  mutants "$p.ref.json" | awk -F: 'NR==FNR { c[$1 ":" $2]; next } ($1 ":" $2) in c' "$p.lines" - > "$p.ref"
  mutants "$p.cand.json" > "$p.cand"
  printf '%-14s ref %3d  diff-lines %3d  missing %3d  extra %3d  (whole package %d)\n' "$name" \
    "$(wc -l < "$p.ref")" "$(wc -l < "$p.cand")" \
    "$(comm -23 "$p.ref" "$p.cand" | wc -l)" "$(comm -13 "$p.ref" "$p.cand" | wc -l)" \
    "$(mutants "$p.ref.json" | wc -l)"
  comm -3 "$p.ref" "$p.cand" | sed 's/^/    /' | cut -d: -f1-3
}

case_body() { project body; sed -i 's/\t\treturn a + b$/\t\treturn a + b + 1/' calc.go; compare body; }
case_struct() { project struct; sed -i 's/^\tX int$/\tX int\n\tY int/; s/\treturn a - b$/\treturn a - b - 1/' calc.go; compare struct; }
case_typeonly() { project typeonly; sed -i 's/^\tX int$/\tX int\n\tY int/' calc.go; compare typeonly; }
case_newfile() { project newfile; printf 'package p\n\nfunc Div(a, b int) int {\n\tif b == 0 {\n\t\treturn 0\n\t}\n\treturn a / b\n}\n' > div.go; compare newfile; }
case_unformatted() { project unformatted; sed -i 's/^\treturn a - b$/\tif a>b {return a-b}; return b-a/' calc.go; compare unformatted; }
case_firstlines() { project firstlines; sed -i '2s/a > 1/a >= 1/' top.go; compare firstlines; }
case_formatonly() { project formatonly; sed -i 's/^\treturn a - b$/\treturn a-b/' calc.go; compare formatonly; }
case_deleted() { project deleted; sed -i '/^\tif a > 0 {$/,/^\t}$/d' calc.go; compare deleted; }
case_twohunks() { project twohunks; sed -i 's/\t\treturn a + b$/\t\treturn a + b + 1/; s/i < b; i++/i <= b; i++/' calc.go; compare twohunks; }
case_movedfunc() { project movedfunc; awk '/^func Sub/{skip=1} skip&&/^}/{skip=0; next} !skip' calc.go > x && mv x calc.go && printf '\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n' >> calc.go; compare movedfunc; }

# nested: a nested repo in the project. todd's shadow copy skips every
# .git dir, and the base adds only the listed files: no gitlink.
case_nested() {
  project nested
  mkdir -p vendored/lib && (cd vendored/lib && git init -q && printf 'package lib\n\nfunc F() int { return 1 }\n' > f.go && git add -A && git -c user.email=t@t -c user.name=t commit -q -m x)
  git add vendored && git commit -q -m nested 2>/dev/null || true
  sed -i 's/\t\treturn a + b$/\t\treturn a + b + 1/' calc.go
  compare nested
  local s; s=$(shadow "$work/nested")
  (cd "$s" && x "$base
git ls-files -s; git diff --name-only HEAD") | sed 's/^/    tracked+diff: /'
}

# config: a hostile global and system config (diff.noprefix, color,
# mnemonic prefixes, an external diff) must not reach the diff mutago reads.
case_config() {
  project config
  sed -i 's/\t\treturn a + b$/\t\treturn a + b + 1/' calc.go
  local s; s=$(shadow "$work/config")
  printf '[diff]\n\tnoprefix = true\n\tmnemonicPrefix = true\n\texternal = false\n[color]\n\tui = always\n' > "$s/.hostile-gitconfig"
  echo "    with the hostile config read (no isolation):"
  (cd "$s" && x "export GIT_CONFIG_GLOBAL=/w/.hostile-gitconfig GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0='*'; ${base#*$'\n'}
git diff --unified=0 HEAD | head -4" 2>&1 | sed 's/^/      /') || true
  s=$(shadow "$work/config")
  cp "$work/config.shadow/.hostile-gitconfig" "$s/" 2>/dev/null || printf '[diff]\n\tnoprefix = true\n' > "$s/.hostile-gitconfig"
  echo "    isolated (the base prelude), hostile config as global and system file:"
  (cd "$s" && x "cp .hostile-gitconfig /etc/gitconfig && cp .hostile-gitconfig \$HOME/.gitconfig && $base
git diff --unified=0 HEAD | head -4" 2>&1 | sed 's/^/      /')
}

# owner: the container user is not the owner of /w (root vs the host
# user). Does git refuse the throwaway repo, and does go build fail or
# stamp VCS info with it?
case_owner() {
  project owner
  mkdir -p cmd/app && printf 'package main\n\nfunc main() {}\n' > cmd/app/main.go
  printf 'package p\n\nimport (\n\t"runtime/debug"\n\t"testing"\n)\n\nfunc TestVCS(t *testing.T) {\n\tb, _ := debug.ReadBuildInfo()\n\tfor _, s := range b.Settings {\n\t\tt.Log(s.Key, s.Value)\n\t}\n}\n' > vcs_test.go
  git add -A && git commit -q -m app
  sed -i 's/\t\treturn a$/\t\treturn a + 0/' top.go
  local s; s=$(shadow "$work/owner")
  (cd "$s" && x "id -u; stat -c '%u' /w; $base
echo \"git status exit: \$(git status --porcelain >/dev/null 2>&1; echo \$?)\"
echo \"git diff exit: \$(git diff --quiet HEAD >/dev/null 2>&1; echo \$?) (1 = differences)\"
go build -o /tmp/app ./cmd/app; echo \"go build exit: \$?\"; go version -m /tmp/app | grep vcs || echo 'no vcs stamp'
go test -count=1 -v -run TestVCS . | grep -E 'vcs|^ok|FAIL' || echo 'go test: no vcs setting'; echo \"go test exit: \$?\"
GOFLAGS=-buildvcs=false go build -o /tmp/app2 ./cmd/app; echo \"go build -buildvcs=false exit: \$?\"" 2>&1 | sed 's/^/    /')
}

cases=${*:-body struct typeonly newfile unformatted firstlines formatonly deleted twohunks movedfunc nested config owner}
for c in $cases; do "case_$c"; done
