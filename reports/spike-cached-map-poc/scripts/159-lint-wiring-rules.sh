export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
grep -v "new-from-merge-base" .golangci.yml | grep -v "^issues:" > golangci-all.tmp.yml
echo "== depguard, debt list of run-locator taken out:"
python3 - <<'PY' 2>/dev/null || awk 'BEGIN{d=0} /run-locator:/{d=1} d&&/# Debt \(#1598\)/{skip=1} skip&&/deny:/{skip=0} !skip' golangci-all.tmp.yml > golangci-nodebt.tmp.yml
import re
s=open('golangci-all.tmp.yml').read()
i=s.index('            # Debt (#1598)'); j=s.index('          deny:', i)
open('golangci-nodebt.tmp.yml','w').write(s[:i]+s[j:])
PY
golangci-lint run -c golangci-nodebt.tmp.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 --output.json.path /w/.poc/159.json ./... > /dev/null 2>&1; echo "rc=$?"
echo "== depguard, as configured:"; golangci-lint run -c golangci-all.tmp.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 ./...; echo "rc=$?"
rm -f golangci-all.tmp.yml golangci-nodebt.tmp.yml
