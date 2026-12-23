export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
import re
p='internal/runport/cached/covcache_test.go'
s=open(p).read()
m=re.search(r'^func keptOfCalc\(\) covermap\.Cache \{\n.*?^\}\n', s, flags=re.M|re.S)
body=m.group(0).replace('func keptOfCalc()','func savedCalc()')
out=[]; 
# the store's tests (which stay) get their own copy of the helper
for name in ['TestSaveLoad','TestSaveLoadRelativeRoot','TestSaveWithoutCacheDir','TestSaveCacheDirMode']:
    fm=re.search(r'^func %s\(t \*testing\.T\) \{\n.*?^\}\n' % name, s, flags=re.M|re.S)
    s=s.replace(fm.group(0), fm.group(0).replace('keptOfCalc()','savedCalc()'))
s=s.rstrip('\n')+'\n\n// savedCalc is the kept map the store\'s tests save: their own copy.\n'+body
open(p,'w').write(s)
PY
gofmt -l internal/runport/cached
