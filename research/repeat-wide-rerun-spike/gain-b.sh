#!/bin/sh
# SPIKE #1633 gain run, part B (in the container): for each mode given
# (off = the last green only, r = the prototype, before = the prototype with
# the before-state by the choice too), from the same snapshot after check 1:
#   c2  the wide edit again with a small change (the method returns another value)
#   c3  a test of the method (a test edit)
#   c4  the method with a wrong value: allowed, not green
#   c5  the method with the right value: green, the record moves
#   c6  a small edit after the green
# The literals differ by mode, so no mode finds the other's builds in Go's cache.
. /s/gain-lib.sh
for m in "$@"; do
	case $m in off) mode=off; s=o ;; r) mode=; s=r ;; before) mode=before; s=b ;; *) exit 2 ;; esac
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
	rm -rf /s/gain/cache-$m && cp -a /s/gain/cache /s/gain/cache-$m
done
chown -R 1000:1000 /s/gain
