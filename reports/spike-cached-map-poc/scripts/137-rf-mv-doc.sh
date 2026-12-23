export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
d=$(go list -m -f '{{.Dir}}' rsc.io/rf@v0.0.0-20260710193434-85dbf8d53aee 2>/dev/null || ls -d $(go env GOMODCACHE)/rsc.io/rf@* | head -1); echo $d
grep -n -i -A28 "^The mv command\|^# mv\|mv old" $d/README.md 2>/dev/null | head -70 || grep -rn -A25 "mv old" $d/*.go | head -60
