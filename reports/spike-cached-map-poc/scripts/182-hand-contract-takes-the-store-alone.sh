export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/testrun/cached/store_test.go'
s=open(p).read()
of='''	of := func(test string, files map[string]string) covermap.Cache {
		return covermap.Cache{Tree: covermap.Tree{Files: files}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: test}}}}
	}
'''
assert of in s; s=s.replace(of,'',1)
a='''			newFunction(t, s, of)
'''
assert a in s; s=s.replace(a,'''			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			newFunction(t, s)
''')
b='''func newFunction(t *testing.T, s testrun.KeptMaps, of func(test string, files map[string]string) covermap.Cache) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
'''
assert b in s; s=s.replace(b,'''func newFunction(t *testing.T, s testrun.KeptMaps) {
'''+of)
open(p,'w').write(s)
PY
