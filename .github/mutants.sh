#!/bin/bash
# The second net behind the guard (#1556): mutago on the lines changed since
# the merge base with $BASE, one package after the other, each against its
# own tests. Fails if a mutant survives, if mutago fails or errors on a
# mutant, or if a package runs over $BUDGET. make mutants runs it.
#
# MUTAGO and .github/mutago.yaml are copies of the guard's version and
# config (mutago and mutagoRun in internal/lang/golang/mutation.go): change
# them together.
set -euo pipefail
MUTAGO=github.com/quality-gates/mutago/v2/cmd/mutago@v2.10.37
: "${COMPOSE:?}" "${BASE:=origin/main}" "${BUDGET:=20m}"
summary=${GITHUB_STEP_SUMMARY:-/dev/null}

# The php service with the php tag, as the guard runs: PHP's adapter too.
run() { $COMPOSE -e GOFLAGS='-tags=php -buildvcs=false' -e CGO_ENABLED=0 php "$@"; }

changed=$(git diff --name-only --diff-filter=d "$BASE"...HEAD -- '*.go' ':(exclude)*_test.go')
[ -n "$changed" ] || { echo "No production Go file changed."; exit 0; }

# Production is what the commands build: no test helpers, no poc/.
built=$(run go list -deps -f '{{if .Module}}{{if .Module.Main}}{{.Dir}}{{end}}{{end}}' ./cmd/...)
pkgs=$(comm -12 <(xargs -n1 dirname <<< "$changed" | sort -u) <(sed 's|^/w/||' <<< "$built" | sort -u))
[ -n "$pkgs" ] || { echo "No package that the commands build changed."; exit 0; }

# go run would turn each of mutago's exit codes into 1.
run go install "$MUTAGO"

failed=0
printf '| package | result | killed | escaped | errored | not compiled | wall |\n|---|---|---|---|---|---|---|\n' >> "$summary"
for pkg in $pkgs; do
	echo "== $pkg"
	rm -f report.json
	start=$SECONDS code=0
	# /w belongs to the host's user, so git needs safe.directory.
	run sh -c 'git config --global --add safe.directory /w && budget=$1 && shift && exec timeout -k 30 "$budget" /go/bin/mutago "$@"' sh "$BUDGET" \
		--config=.github/mutago.yaml --git-diff-lines --git-diff-base="$BASE" --timeout-coefficient=3 \
		--fail-on-escaped --logger-github --output-statuses=ex "./$pkg" < /dev/null || code=$?
	counts='- | - | - | -' errored=0
	if [ -f report.json ]; then
		counts=$(jq -r '.stats | "\(.killedCount) | \(.escapedCount) | \(.errorCount) | \(.skippedCount)"' report.json)
		errored=$(jq .stats.errorCount report.json)
	fi
	case $code in
	0) if [ "$errored" = 0 ]; then result=passed; else result='mutago errored on a mutant'; fi ;;
	4) result='mutants survive' ;;
	124 | 137) result="capped at $BUDGET, not judged" ;;
	*) result="mutago failed (exit $code)" ;;
	esac
	if [ "$result" != passed ]; then
		failed=1
		echo "::error title=Mutants of $pkg::$result"
	fi
	echo "$pkg: $result, $((SECONDS - start)) s"
	echo "| $pkg | $result | $counts | $((SECONDS - start)) s |" >> "$summary"
done
exit $failed
