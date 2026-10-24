#!/bin/sh
# PoC for #180: judge a test refactor in a package without production code.
# mutago mutates calc; its --exec script runs the tests of the test-only
# package e2e instead of calc's own (none). Run once with the strong test
# (before) and once with a weakened one (after): mutants killed before but
# not after are what a test-weakened verdict would list.
#
# Usage: TODD_EXEC='docker compose run --rm -T go' ./run.sh <empty work dir>
# (the work dir needs todd's compose.yaml; mounted at /w).
set -eu
work=$1
here=$(cd "$(dirname "$0")" && pwd)
mutago=github.com/quality-gates/mutago/v2/cmd/mutago@v2.10.37

for side in before after; do
	d=$work/$side
	mkdir -p "$d/calc" "$d/e2e"
	cp "$here/../../compose.yaml" "$d/"
	printf 'module example.com/poc\n\ngo 1.24\n' >"$d/go.mod"
	printf 'json_output: true\nskip_without_test: false\n' >"$d/mutago.yaml"
	cat >"$d/calc/calc.go" <<'EOF'
package calc

func Add(a, b int) int {
	if a < 0 {
		return 0
	}
	return a + b
}
EOF
	if [ "$side" = before ]; then
		second='	if calc.Add(-1, 3) != 0 {
		t.Fatal("want 0")
	}'
	else
		second='	_ = calc.Add(-1, 3) // weakened: the a < 0 branch is no longer checked'
	fi
	cat >"$d/e2e/e2e_test.go" <<EOF
package e2e

import (
	"testing"

	"example.com/poc/calc"
)

func TestAdd(t *testing.T) {
	if calc.Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
$second
}
EOF
	# Per mutant: put it in place, run the covering tests, restore.
	# go-mutesting's convention: 0 = killed, 1 = survived, 2 = skip.
	cat >"$d/exec.sh" <<'EOF'
#!/bin/sh
cp "$MUTATE_ORIGINAL" "$MUTATE_ORIGINAL.orig"
cp "$MUTATE_CHANGED" "$MUTATE_ORIGINAL"
if ! go vet ./calc >/dev/null 2>&1; then rc=skip
elif go test -count=1 -run '^TestAdd$' ./e2e >/dev/null 2>&1; then rc=survived
else rc=killed; fi
mv "$MUTATE_ORIGINAL.orig" "$MUTATE_ORIGINAL"
case $rc in killed) exit 0;; survived) exit 1;; *) exit 2;; esac
EOF
	chmod +x "$d/exec.sh"
	echo "== $side"
	(cd "$d" && $TODD_EXEC sh -c "CGO_ENABLED=0 go run $mutago --config=mutago.yaml --exec=/w/exec.sh --exec-timeout=60 ./calc") |
		grep -E '^(KILLED|ESCAPED)|mutation score'
done
