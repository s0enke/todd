export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/runwire/maptimeout_test.go'
s=open(p).read()
a='runport.Maps(wiredMaps{git.Adapter{}, emptyOnTimeout{}, c}).Map('
assert s.count(a)==1
open(p,'w').write(s.replace(a,'wiredMaps{git.Adapter{}, emptyOnTimeout{}, c}.Map('))
PY
