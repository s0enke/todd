export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
import re
p='internal/covermap/covcache.go'
s=open(p).read()
n=re.sub(r'^import ("[^"]+")$', r'import (\n\t\1\n)', s, count=1, flags=re.M)
assert n!=s
open(p,'w').write(n)
PY
