export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/testrun/plain/mapsport.go'
s=open(p).read()
a='''	Inner interface {
		Map(q testrun.MapQ) testrun.MapA
		Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
	}
'''
b='''	Inner interface {
		Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
	}
'''
assert a in s; open(p,'w').write(s.replace(a,b))
PY
