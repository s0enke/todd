#!/bin/sh
# SPIKE #1633 gain run, part C (in the container): as gain-b.sh, for the
# later variants, with the binary built again from /s/todd first.
#   r2        R, and the map refresh reads the proven map too
#   before    R, and the before-state by the choice too
#   r2before  both
. /s/gain-lib.sh
(cd /s/todd && go build -o /s/gain/todd ./cmd/todd) || exit 2
for m in "$@"; do
	case $m in r2) s=s ;; before) s=b ;; r2before) s=t ;; *) exit 2 ;; esac
	mode=$m
	rm -rf /s/gain/cache && cp -a /s/gain/cache-snap /s/gain/cache
	git -C $P checkout -q -- . && git -C $P clean -fdq
	echo "== mode $m" | tee -a /s/gain/steps.log
	method "b$s" | step "c2-$m" "$mode" $TOY
	newtest "c$s" | step "c3-$m" "$mode" $MAN
	method "x$s" | step "c4-$m" "$mode" $TOY
	method "c$s" | step "c5-$m" "$mode" $TOY
	method "c$s" | sed "s/return \"c$s\"/return \"d$s\"/" | step "c6-$m" "$mode" $TOY
	git -C $P status --short > /s/gain/status-$m
	find /s/gain/cache -name '*.json' -exec ls -l {} + > /s/gain/cache-files-$m
done
chown -R 1000:1000 /s/gain
