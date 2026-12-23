export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/runport/cached/maps_test.go'
s=open(p).read()
old='''var (
	calc = covcache.Tree{Files: map[string]string{"calc.go": "a"}}
	add  = lang.Unit{Package: "p", Test: "TestAdd"}
	both = lang.CoverageMap{Units: []lang.Unit{add, {Package: "p", Test: "TestSub", Failed: true}}}
)
'''
new='''var calc = covcache.Tree{Files: map[string]string{"calc.go": "a"}}

var add = lang.Unit{Package: "p", Test: "TestAdd"}

var both = lang.CoverageMap{Units: []lang.Unit{add, {Package: "p", Test: "TestSub", Failed: true}}}
'''
assert old in s
open(p,'w').write(s.replace(old,new))
PY
