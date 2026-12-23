export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
import re
p='internal/testrun/cached/maps.go'
s=open(p).read()
a='''	Inner testrun.Maps
'''
assert a in s; s=s.replace(a,'''	Inner Runs
''')
a='''	if q.Only != nil {
		return c.Inner.Map(q) // some units' coverage: no map of the tree, none kept
	}
'''
assert a in s; s=s.replace(a,'')
a='c.Inner.Map(testrun.MapQ{Root: q.Root, Files: q.Files, Only: only})'
assert a in s; s=s.replace(a,'c.Inner.Units(q.Root, q.Files, only)')
open(p,'w').write(s)

p='internal/testrun/cached/maps_test.go'
s=open(p).read()
a='''// mapsOverFake is'''
b='''// asked is one question to the fake coverage run.
type asked struct {
	Root  string
	Files map[string]string
	Only  []lang.Unit
}

// runsFake answers each coverage run with A and keeps what it was asked.
type runsFake struct {
	A     testrun.MapA
	Asked []asked
}

func (r *runsFake) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	r.Asked = append(r.Asked, asked{root, files, only})
	return r.A
}

'''
assert a in s; s=s.replace(a,b+a)
s=s.replace('inner *testruntest.Maps','inner *runsFake').replace('inner: &testruntest.Maps{A: a}','inner: &runsFake{A: a}')
s=s.replace('want := []testrun.MapQ{','want := []asked{')
# the pass-through test goes with the branch
m=re.search(r'// Some units\' coverage is no map of the tree.*?\n}\n', s, re.S)
assert m; s=s[:m.start()]+s[m.end():]
open(p,'w').write(s.rstrip('\n')+'\n')

p='internal/testrun/cached/maps_files_test.go'
s=open(p).read()
s=s.replace('inner *testruntest.Maps','inner *runsFake').replace('&testruntest.Maps{','&runsFake{')
s=s.replace('\t"github.com/s0enke/todd/internal/testrun/testruntest"\n','')
open(p,'w').write(s)
PY
grep -n "Only\|testruntest" internal/testrun/cached/maps.go internal/testrun/cached/maps_test.go internal/testrun/cached/maps_files_test.go | cut -c1-140
