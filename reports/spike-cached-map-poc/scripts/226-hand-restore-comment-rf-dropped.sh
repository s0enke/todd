export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/testrun/maps.go'
s=open(p).read()
a='''	Root  string // the project's root
	Files map[string]string
'''
b='''	Root  string            // the project's root
	Files map[string]string // files set over the root's
'''
assert a in s; open(p,'w').write(s.replace(a,b))
PY
